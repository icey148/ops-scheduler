package main

import (
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"net/http"
	"time"
)

// GetShiftInstancesAPI 获取指定时间范围内的班次实例
// 该函数从查询参数中获取开始和结束时间，查询数据库中所有活跃状态的班次，
// 并根据班次的重复规则展开生成指定时间范围内的班次实例
// 参数:
//
//	c: gin框架的上下文对象，用于处理HTTP请求和响应
//
// 返回值:
//
//	无显式返回值，通过c.JSON向客户端返回JSON格式的班次实例数据
func GetShiftInstancesAPI(c *gin.Context) {
	start, _ := time.Parse(time.RFC3339, c.Query("start"))
	end, _ := time.Parse(time.RFC3339, c.Query("end"))

	var shifts []OpsShift
	db.Where("status = ?", "active").Find(&shifts)

	var all []ShiftInstance

	for _, s := range shifts {
		var rec OpsShiftRecurrence
		var rule *OpsShiftRecurrence

		// 处理重复班次的规则查询
		if s.IsRecurring {
			if err := db.Debug().Where("shift_id = ?", s.ID).First(&rec).Error; err == nil {
				rule = &rec
			}
		}

		// 根据班次和重复规则展开生成指定时间范围内的班次实例
		all = append(all, ExpandShift(s, rule, start, end)...)
	}

	c.JSON(200, gin.H{"data": all})
}

// CreateShift 创建一个新的运维轮班记录
// 该函数处理HTTP POST请求，接收轮班信息并将其保存到数据库中
// 如果是重复轮班，还会创建相应的重复规则记录
// 参数:
//
//	c: gin框架的上下文对象，包含HTTP请求信息和响应方法
//
// 返回值: 无返回值，通过HTTP响应返回结果
func CreateShift(c *gin.Context) {
	var req struct {
		Region      string      `json:"region"`
		SpocName    string      `json:"spocName"`
		SpocEmail   string      `json:"spocEmail"`
		StartTime   string      `json:"start"`
		EndTime     string      `json:"end"`
		IsRecurring bool        `json:"isRecurring"`
		Recurrence  *Recurrence `json:"recurrence"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	startTIme, _ := time.Parse("2006-01-02T15:04", req.StartTime)
	EndTime, _ := time.Parse("2006-01-02T15:04", req.EndTime)

	// 使用数据库事务创建轮班记录和可选的重复规则记录
	err := db.Transaction(func(tx *gorm.DB) error {
		shift := OpsShift{
			ID:          uuid.New(),
			Region:      req.Region,
			SpocName:    req.SpocName,
			SpocEmail:   req.SpocEmail,
			StartTime:   startTIme,
			EndTime:     EndTime,
			IsRecurring: req.IsRecurring,
			Status:      "active",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		if err := tx.Create(&shift).Error; err != nil {
			return err
		}

		// 如果是重复轮班且提供了重复规则，则创建重复规则记录
		if req.IsRecurring && req.Recurrence != nil {
			rec := OpsShiftRecurrence{
				ID:        uuid.New(),
				ShiftID:   shift.ID,
				Frequency: req.Recurrence.Frequency,
				Interval:  req.Recurrence.Interval,
				EndType:   req.Recurrence.EndType,
				EndCount:  req.Recurrence.EndCount,
				EndDate:   req.Recurrence.EndDate,
			}
			if err := tx.Create(&rec).Error; err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.Status(201)
}

// DeleteOccurrence 删除指定班次的某个 occurrence
// 该函数通过在 ShiftException 表中创建一条记录来标记删除
// 参数:
//
//	c: gin 上下文，包含请求参数和响应方法
//
// 返回值:
//
//	无返回值，直接通过 c.JSON 或 c.Status 返回响应
func DeleteOccurrence(c *gin.Context) {
	shiftID := uuid.MustParse(c.Param("id"))

	var req struct {
		Occurrence int `json:"occurrence"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	ex := ShiftException{
		ID:         uuid.New(),
		ShiftID:    shiftID,
		Occurrence: req.Occurrence,
		IsDeleted:  true,
	}

	// 使用 OnConflict 子句处理冲突，如果记录已存在则更新 is_deleted 字段为 true
	db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "shift_id"}, {Name: "occurrence"}},
		DoUpdates: clause.Assignments(map[string]interface{}{"is_deleted": true}),
	}).Create(&ex)

	c.Status(204)
}

// UpdateSeries 更新系列班次信息
// 该函数接收HTTP请求参数，更新OpsShift表和OpsShiftRecurrence表中的相关记录
// 使用事务确保数据一致性
// 参数:
//
//	c: gin框架的上下文对象，包含HTTP请求信息和响应方法
//
// 返回值: 无返回值，通过HTTP响应返回结果
func UpdateSeries(c *gin.Context) {
	// 从URL参数中解析shift ID
	shiftID := uuid.MustParse(c.Param("id"))

	var req struct {
		Region     string     `json:"region"`
		StartTime  time.Time  `json:"startTime"`
		EndTime    time.Time  `json:"endTime"`
		Recurrence Recurrence `json:"recurrence"`
	}

	// 在事务中执行数据库更新操作，确保数据一致性
	err := db.Transaction(func(tx *gorm.DB) error {
		// 更新OpsShift表中的区域、开始时间和结束时间字段
		if err := tx.Model(&OpsShift{}).
			Where("id = ?", shiftID).
			Updates(map[string]interface{}{
				"region":     req.Region,
				"start_time": req.StartTime,
				"end_time":   req.EndTime,
			}).Error; err != nil {
			return err
		}

		// 更新OpsShiftRecurrence表中的重复规则信息
		return tx.Model(&OpsShiftRecurrence{}).
			Where("shift_id = ?", shiftID).
			Updates(req.Recurrence).Error
	})

	// 处理数据库操作错误，返回HTTP 500错误响应
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	// 返回HTTP 200成功状态
	c.Status(200)
}

// SkipFuture 跳过未来的班次安排
// 该函数根据提供的班次ID和起始发生次数，为后续的班次创建异常记录并标记为删除
// 参数:
//
//	c: gin框架的上下文对象，包含请求参数和响应方法
//	  - 路径参数: id (班次ID)
//	  - 请求体: JSON格式，包含fromOccurrence字段表示起始发生次数
//
// 返回值:
//
//	无返回值，直接通过上下文返回HTTP状态码200
func SkipFuture(c *gin.Context) {
	shiftID := uuid.MustParse(c.Param("id"))

	var req struct {
		FromOccurrence int `json:"fromOccurrence"`
	}

	// 解析请求体
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// 循环创建异常记录，跳过从指定次数开始的未来班次
	// 假设最多 skip 100 次（防止爆）
	for i := req.FromOccurrence; i < req.FromOccurrence+100; i++ {
		ex := ShiftException{
			ID:         uuid.New(),
			ShiftID:    shiftID,
			Occurrence: i,
			IsDeleted:  true,
		}
		db.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "shift_id"}, {Name: "occurrence"}},
			DoUpdates: clause.Assignments(map[string]interface{}{"is_deleted": true}),
		}).Create(&ex)
	}

	c.Status(200)
}

// DeleteSeries 删除班次信息
// 该函数通过ID软删除指定的班次记录，将状态更新为deleted
// 参数:
//
//	c: gin框架的上下文对象，包含请求参数和响应方法
//
// 返回值:
//
//	无返回值，通过HTTP响应返回操作结果
func DeleteSeries(c *gin.Context) {
	shiftID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid shift id"})
		return
	}

	err = db.Transaction(func(tx *gorm.DB) error {
		// 校验班次是否存在且状态为活跃
		var shift OpsShift
		if err := tx.
			Where("id = ? AND status = 'active'", shiftID).
			First(&shift).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("shift not found")
			}
			return err
		}

		// 执行软删除操作，更新班次状态为已删除
		if err := tx.
			Model(&OpsShift{}).
			Where("id = ?", shiftID).
			Updates(map[string]interface{}{
				"status":     "deleted",
				"updated_at": time.Now(),
			}).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		c.JSON(404, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

// EditOccurrence 编辑班次异常发生时间
// 该函数接收一个HTTP请求，解析班次ID和请求参数，验证时间顺序，
// 然后在数据库中创建或更新班次异常记录
// 参数:
//
//	c: gin框架的上下文对象，包含HTTP请求信息和响应方法
func EditOccurrence(c *gin.Context) {
	shiftID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid shift id"})
		return
	}

	var req EditOccurrenceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	if !req.EndTime.After(req.StartTime) {
		c.JSON(400, gin.H{"error": "endTime must be after startTime"})
		return
	}

	ex := OpsShiftException{
		ID:           uuid.New(),
		ShiftID:      shiftID,
		Occurrence:   req.Occurrence,
		IsDeleted:    false,
		NewStartTime: &req.StartTime,
		NewEndTime:   &req.EndTime,
	}

	// Upsert（存在则覆盖）
	err = db.Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "shift_id"},
			{Name: "occurrence"},
		},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"new_start_time": req.StartTime,
			"new_end_time":   req.EndTime,
			"is_deleted":     false,
		}),
	}).Create(&ex).Error

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusOK)
}

type Recurrence struct {
	Frequency string // daily / weekly
	Interval  int
	EndType   string // never / count / date
	EndCount  int
	EndDate   time.Time
}

type ShiftCore struct {
	ID          string
	StartTime   time.Time
	EndTime     time.Time
	IsRecurring bool
}

type ShiftView struct {
	Region    string
	SPOCName  string
	SPOCEmail string
}

type Shift struct {
	Core ShiftCore
	View ShiftView
}

type ShiftException struct {
	Occurrence   int
	IsDeleted    bool
	NewStartTime *time.Time
	NewEndTime   *time.Time
	ID           uuid.UUID
	ShiftID      uuid.UUID
}
