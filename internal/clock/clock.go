package clock

import "time"

// Clock 提供当前时间，便于测试注入。
type Clock interface {
	Now() time.Time
}
