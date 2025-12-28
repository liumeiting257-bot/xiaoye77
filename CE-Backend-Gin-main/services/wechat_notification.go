package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"saas-backend-gin/config"
	"saas-backend-gin/database"
	"saas-backend-gin/models"
)

type WechatNotificationService struct {
	webhookURL string
}

var wechatNotificationInstance *WechatNotificationService

func GetWechatNotificationService() *WechatNotificationService {
	if wechatNotificationInstance == nil {
		cfg := config.LoadConfig()
		wechatNotificationInstance = &WechatNotificationService{
			webhookURL: cfg.WechatBotWebhook,
		}
	}
	return wechatNotificationInstance
}

// SendScheduleReminder 发送日程提醒到企业微信群
func (s *WechatNotificationService) SendScheduleReminder(schedule models.Schedule, user models.User, wechatUserID string) error {
	if s.webhookURL == "" {
		log.Println("WECHAT_BOT_WEBHOOK not configured, skipping notification")
		return nil
	}

	// 构造消息内容
	content := ""

	// 如果没有配置企业微信ID，在消息开头显示用户名
	if wechatUserID == "" {
		content = fmt.Sprintf("【%s】\n\n", user.Username)
	}

	// 将 UTC 时间转换为本地时间（东八区）
	location, _ := time.LoadLocation("Asia/Shanghai")
	localStartTime := schedule.StartTime.In(location)

	content += fmt.Sprintf(
		"📅 日程提醒\n\n"+
			"标题：%s\n"+
			"时间：%s\n",
		schedule.Title,
		localStartTime.Format("2006-01-02 15:04"),
	)

	if schedule.Description != nil && *schedule.Description != "" {
		content += fmt.Sprintf("描述：%s\n", *schedule.Description)
	}

	if schedule.Location != nil && *schedule.Location != "" {
		content += fmt.Sprintf("地点：%s\n", *schedule.Location)
	}

	// 构造企业微信消息体
	textContent := map[string]interface{}{
		"content": content,
	}

	// 只有配置了企业微信ID或手机号时才添加 @
	if wechatUserID != "" {
		textContent["mentioned_list"] = []string{wechatUserID}
	} else {
		// 尝试从绑定表读取
		var wechatTemp models.UserWechatTemp
		if err := database.DB.Where("user_id = ?", user.ID).First(&wechatTemp).Error; err == nil {
			if wechatTemp.WechatUserID != "" {
				textContent["mentioned_list"] = []string{wechatTemp.WechatUserID}
			}
			if wechatTemp.WechatMobile != nil && *wechatTemp.WechatMobile != "" {
				textContent["mentioned_mobile_list"] = []string{*wechatTemp.WechatMobile}
			}
		}
	}

	// 发送前打印调试信息
	if ml, ok := textContent["mentioned_list"]; ok {
		log.Printf("WeChat mention_list: %v", ml)
	} else {
		log.Printf("WeChat mention_list: <none>")
	}
	if mml, ok := textContent["mentioned_mobile_list"]; ok {
		log.Printf("WeChat mention_mobile_list: %v", mml)
	} else {
		log.Printf("WeChat mention_mobile_list: <none>")
	}
	log.Printf("WeChat content preview: %s", content)

	message := map[string]interface{}{
		"msgtype": "text",
		"text":    textContent,
	}

	// 发送 HTTP 请求
	jsonData, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post(s.webhookURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 企业微信机器人即便错误也会返回 200，需要解析 body 的 errcode
	var respBody struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&respBody); err != nil {
		return fmt.Errorf("failed to decode webhook response: %w", err)
	}

	log.Printf("WeChat webhook response: errcode=%d, errmsg=%s", respBody.ErrCode, respBody.ErrMsg)
	if respBody.ErrCode != 0 {
		return fmt.Errorf("wechat webhook error: errcode=%d, errmsg=%s", respBody.ErrCode, respBody.ErrMsg)
	}

	log.Printf("Successfully sent WeChat notification for schedule: %s (userId=%s)", schedule.Title, wechatUserID)
	return nil
}

// SendScheduleStatusPrompt 发送日程状态提示到企业微信群
func (s *WechatNotificationService) SendScheduleStatusPrompt(schedule models.Schedule, user models.User, wechatUserID string, prompt string) error {
	if s.webhookURL == "" {
		log.Println("WECHAT_BOT_WEBHOOK not configured, skipping notification")
		return nil
	}

	content := ""
	if wechatUserID == "" {
		content = fmt.Sprintf("【%s】\n\n", user.Username)
	}

	location, _ := time.LoadLocation("Asia/Shanghai")
	localStartTime := schedule.StartTime.In(location)

	content += fmt.Sprintf(
		"%s\n\n"+
			"标题：%s\n"+
			"开始：%s\n",
		prompt,
		schedule.Title,
		localStartTime.Format("2006-01-02 15:04"),
	)

	if schedule.EndTime != nil {
		content += fmt.Sprintf("结束：%s\n", schedule.EndTime.In(location).Format("2006-01-02 15:04"))
	} else {
		content += "结束：未设置\n"
	}

	if schedule.Description != nil && *schedule.Description != "" {
		content += fmt.Sprintf("描述：%s\n", *schedule.Description)
	}

	if schedule.Location != nil && *schedule.Location != "" {
		content += fmt.Sprintf("地点：%s\n", *schedule.Location)
	}

	textContent := map[string]interface{}{
		"content": content,
	}

	if wechatUserID != "" {
		textContent["mentioned_list"] = []string{wechatUserID}
	} else {
		var wechatTemp models.UserWechatTemp
		if err := database.DB.Where("user_id = ?", user.ID).First(&wechatTemp).Error; err == nil {
			if wechatTemp.WechatUserID != "" {
				textContent["mentioned_list"] = []string{wechatTemp.WechatUserID}
			}
			if wechatTemp.WechatMobile != nil && *wechatTemp.WechatMobile != "" {
				textContent["mentioned_mobile_list"] = []string{*wechatTemp.WechatMobile}
			}
		}
	}

	// 发送前打印调试信息
	if ml, ok := textContent["mentioned_list"]; ok {
		log.Printf("WeChat mention_list: %v", ml)
	} else {
		log.Printf("WeChat mention_list: <none>")
	}
	if mml, ok := textContent["mentioned_mobile_list"]; ok {
		log.Printf("WeChat mention_mobile_list: %v", mml)
	} else {
		log.Printf("WeChat mention_mobile_list: <none>")
	}
	log.Printf("WeChat content preview: %s", content)

	message := map[string]interface{}{
		"msgtype": "text",
		"text":    textContent,
	}

	jsonData, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post(s.webhookURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	var respBody struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&respBody); err != nil {
		return fmt.Errorf("failed to decode webhook response: %w", err)
	}

	log.Printf("WeChat webhook response: errcode=%d, errmsg=%s", respBody.ErrCode, respBody.ErrMsg)
	if respBody.ErrCode != 0 {
		return fmt.Errorf("wechat webhook error: errcode=%d, errmsg=%s", respBody.ErrCode, respBody.ErrMsg)
	}

	log.Printf("Successfully sent WeChat status prompt for schedule: %s (userId=%s)", schedule.Title, wechatUserID)
	return nil
}
