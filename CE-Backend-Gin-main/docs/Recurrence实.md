
  后端技术方案：基于原生 Go 的可溯源重复日程系统

  1. 核心策略：模版与实例分离 (Template & Instance)
  为了完美支持 AI 分析用户行为（完成率、拖延习惯），我们需要将“日程规则”和“实际执行的日程”分开。

   * Template (模版)：用户设定的规则（例如：每周一跑步）。这是一个“虚”的记录，不在日历视图上直接展示，只用于生成实例。
   * Instance
     (实例)：根据模版生成的具体某一天要执行的任务（例如：2025年12月8日的跑步）。这是用户实际看到、打钩完成的记录。

  1. 数据库模型调整 (Database Schema)

  在 models/schedule.go 中，建议对 Schedule 模型进行逻辑上的扩充（通过新增字段）：

  A. 新增核心字段
  我们不加一大堆 is_daily, is_weekly 字段，而是用一个 JSON 结构存储配置，保持表结构干净。

   1. `RecurrenceConfig` (String/JSON 类型): 存储重复配置。
       * 如果有值，说明它是模版或者带有规则的实例。
       * 如果为空，说明是普通的一次性日程。
   2. `ParentID` (Int/UUID):
       * 指向模版 ID。
       * 如果这条记录是根据模版自动生成的，这里必须填上模版的 ID。
       * 用于 AI 统计：“查询 ParentID 为 100 的所有任务，看用户完成了多少次”。
   3. `IterationIndex` (Int):
       * 第几次重复（1, 2, 3...）。便于统计和排序。

  B. RecurrenceConfig 的 JSON 结构定义
  这是一个简化版的规则，后端解析起来非常容易：

   1 {
   2   "type": "daily",       // 枚举: daily, weekly, monthly, yearly
   3   "interval": 1,         // 间隔: 每 1 天/周...
   4   "days_of_week": [1, 3, 5], // 仅 Weekly 有效: 周一、三、五 (0=周日, 1=周一...)
   5   "end_type": "never",   // 枚举: never(无限), count(次数), date(截止日期)
   6   "end_value": ""        // 对应的值: null, 10(次), "2026-01-01"(日期)
   7 }

  3. 核心业务逻辑 (Business Logic)

  这是工程师最关心的部分：“我不引用库，我该怎么算时间？”

  逻辑一：创建重复日程
  当用户创建一个重复日程时：
   1. 保存模版：将请求存为一条 Schedule，标记为隐藏（或专门的模版状态），存入 RecurrenceConfig。
   2. 生成首个实例：根据模版的 start_time，直接复制一份数据，ParentID 指向模版，存入数据库。

  逻辑二：任务完成与裂变 (The Trigger)
  定时任务 (Cron) 检测到某条日程过期/完成时：

   1. 检查该日程是否有 RecurrenceConfig 且 ParentID 不为空（说明它是系列任务的一部分）。
   2. 计算下一次时间 (`NextTime`)：
       * 这是不引入库的核心代码逻辑，利用 Go 的 time.AddDate。

    1     // 伪代码逻辑演示
    2     func CalculateNextTime(currentStart time.Time, config RecurrenceConfig) time.Time {
    3         switch config.Type {
    4         case "daily":
    5             // 简单：当前时间 + (间隔 * 1天)
    6             return currentStart.AddDate(0, 0, config.Interval)
    7         case "weekly":
    8             // 稍难：当前时间 + (间隔 * 1周)，但在同一周内可能还有其他天（如周一完了是周三）
    9             // 算法：遍历 config.DaysOfWeek，找到比今天是周几大的那一天。
   10             // 如果这周没了，就跳到下周的 DaysOfWeek[0]。
   11             return nextWeekDayLogic(...)
   12         case "monthly":
   13             // 简单：当前时间 + (间隔 * 1月)
   14             // Go 自动处理：1月31日 + 1个月 = 3月3日 (默认逻辑)，
   15             // *注意*：工程师需要写两行代码处理这种“月末溢出”情况，通常策略是“取当月最后一天”。
   16             return currentStart.AddDate(0, config.Interval, 0)
   17         }
   18         return time.Time{}
   19     }
   3. 生成新实例：
       * 如果计算出的 NextTime 没有超过截止条件 (end_type)。
       * Insert 一条新的 Schedule 记录：
           * Title: 继承模版
           * StartTime: NextTime
           * ParentID: 继承
           * RecurrenceConfig: 继承（为了方便下次计算）
           * Status: Pending

  1. 对 AI 分析的巨大价值

  由于我们采用了“保留记录”（即每次重复都在数据库里有一条真实的行）：

   1. 行为习惯分析：
       * AI 可以查询：SELECT * FROM schedules WHERE parent_id = X。
       * 结果：用户本来设定“每周健身”，系统生成了 10 条，但他只把其中 3 条的状态改为了 Completed，剩下 7 条是 Expired。
       * AI 结论：“主人，您周五健身的缺席率高达
         80%，建议将周五的计划改到周六。”（如果只改时间戳不留记录，这种深度建议是不可能做到的）。
   2. 记忆增强：
       * 当用户问：“我上个月哪天请假了？”
       * 因为历史数据都在，AI 只要检索历史的 Instance 即可。

  5. 总结：给后端工程师的简报

  > 任务：实现重复日程功能
  > 约束：不引入第三方复杂库，使用原生 Go time 包。
  > 数据结构：采用 JSON 字段存配置，采用 ParentID 关联实例与模版。
  > 生成策略：懒加载 (Lazy
  Generation)。不要一次性生成未来一年的数据。只在“创建时”生成第一条，在“当前这条结束/完成时”生成下一条。
  > 注意事项：
  > 1.  处理好“按月重复”时的月末日期问题（如 1.31 -> 2.28）。
  > 2.  所有生成的子任务必须带有 ParentID，以便后续做数据聚合。

  这套方案既满足了你作为产品经理对数据价值的追求，又把工程复杂度控制在了完全可控的范围内。