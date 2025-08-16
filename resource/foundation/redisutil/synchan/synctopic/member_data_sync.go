package synctopic

import (
	"foundation/general"
	platform_proto "proto/platform/go"
)

type MemberMessage struct {
	MemberId general.MemberId
	Success  platform_proto.BoolEnum
	Msg      string
}
