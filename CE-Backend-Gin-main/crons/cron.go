package crons

import (
	"log"

	"saas-backend-gin/services"

	"github.com/robfig/cron/v3"
)

var cronInstance *cron.Cron

// InitCronJobs 初始化定时任务
func InitCronJobs() {
	cronInstance = cron.New(cron.WithSeconds()) // 支持秒级精度

	reminderService := services.GetReminderService()
	scheduleStatusService := services.GetScheduleStatusService()
	recurrenceService := services.GetRecurrenceService()

	// 每分钟检查提醒
	cronInstance.AddFunc("0 * * * * *", func() {
		log.Println("Running reminder check...")
		reminderService.CheckAndSendReminders()
	})

	// 每5分钟更新日程状态
	cronInstance.AddFunc("0 */5 * * * *", func() {
		log.Println("Updating schedule statuses...")
		scheduleStatusService.UpdateScheduleStatuses()
	})

	// 每天凌晨 2 点清理历史提醒记录
	cronInstance.AddFunc("0 0 2 * * *", func() {
		log.Println("Cleaning up old reminders...")
		reminderService.CleanupOldReminders()
	})

	// 每10分钟检查并生成重复日程的下一个实例
	cronInstance.AddFunc("0 */10 * * * *", func() {
		log.Println("Running recurrence generation...")
		recurrenceService.ScanAndGenerateInstances()
	})

	cronInstance.Start()
	log.Println("Cron jobs initialized")
}

// StopCronJobs 停止定时任务
func StopCronJobs() {
	if cronInstance != nil {
		cronInstance.Stop()
		log.Println("Cron jobs stopped")
	}
}
