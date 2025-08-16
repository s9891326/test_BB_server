package synctopic

import (
	"foundation/general"
)

type LevelMessage struct {
	MemberId     general.MemberId
	Level        int32
	LevelExp     int64
	LevelExpNext int64
}
