package model

import "fmt"

type GameStat struct {
	UserID       uint `gorm:"primaryKey"`
	LevelID      int  `gorm:"primaryKey"` // 0 for Global Summary
	ClearTime    int  `json:"clear_time"` // ms
	CollectedNum int  `json:"collected_num"`
	TotalNum     int  `json:"total_num"`
}

type GameStatReq struct {
	LevelID   int `json:"level_id" binding:"required"`
	TimeMs    int `json:"time_ms" binding:"required"`
	Collected int `json:"collected" binding:"required"`
	Total     int `json:"total" binding:"required"`
}

func (g *GameStat) GetCollectionRate() string {
	// 返回 "3/5" 格式
	return fmt.Sprintf("%d/%d", g.CollectedNum, g.TotalNum)
}
