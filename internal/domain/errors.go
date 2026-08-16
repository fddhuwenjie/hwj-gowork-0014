package domain

import "errors"

var (
	ErrHoseNotFound        = errors.New("水带不存在")
	ErrHoseAlreadyExists   = errors.New("水带序列号已存在")
	ErrHoseNotAvailable    = errors.New("水带当前不可配发")
	ErrHoseAlreadyAssigned = errors.New("水带已配发给其他车辆")
	ErrInvalidTestResult   = errors.New("无效的试验结果")
	ErrInvalidReturnCondition = errors.New("无效的退回检查结果")
	ErrInvalidState        = errors.New("当前状态不允许该操作")
	ErrVehicleEmpty        = errors.New("车辆ID不能为空")
)
