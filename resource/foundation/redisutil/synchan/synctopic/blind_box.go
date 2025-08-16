package synctopic

import "foundation/general"

type BlindBoxMessage struct {
	BoxUUid string
	general.BlindBox
	ProbReels []ProbReel
}

type ProbReel struct {
	SkinId int32
	Weight int32
}
