package synctopic

import (
	"foundation/defaultvalue"
	"foundation/general"
	"sync"

	"github.com/shopspring/decimal"
)

var LevleThresholdCache *levelCache = &levelCache{
	levelMap: make(map[int32]general.PlatformLevelThreshold)}

func levelCacheInit() {
	for _, v := range defaultvalue.DefaultLevel {
		LevleThresholdCache.levelMap[v.Level] = v
	}
}

type levelCache struct {
	rw       sync.RWMutex
	levelMap map[int32]general.PlatformLevelThreshold
}

func (c *levelCache) CheckOverFlow(level int32, totalExp decimal.Decimal) (expOverflow, levelExpNext int64) {
	c.rw.RLock()
	defer c.rw.RUnlock()
	levelInfo, ok := c.levelMap[level]
	if !ok {
		return 0, 0
	}

	if level == 1 {
		return totalExp.IntPart(), levelInfo.LevelExpTotal.IntPart()
	}
	prevLevelInfo, ok := c.levelMap[level-1]
	if !ok {
		return totalExp.IntPart(), levelInfo.LevelExpTotal.IntPart()
	}

	return totalExp.Sub(prevLevelInfo.LevelExpTotal).IntPart(), levelInfo.LevelExpTotal.Sub(totalExp).IntPart()
}

func (c *levelCache) Check(
	level int32, totalExp decimal.Decimal) (nextLevel int32, expOverflow, levelExpNext int64) {
	c.rw.RLock()
	defer c.rw.RUnlock()

	var prevLevelInfo general.PlatformLevelThreshold

	nextLevel = level
	leveUp := false
	for {
		nextLevelInfo, ok := c.levelMap[nextLevel]
		if !ok {
			return level, 0, 0
		}

		if totalExp.GreaterThanOrEqual(nextLevelInfo.LevelExpTotal) {
			prevLevelInfo = nextLevelInfo
			nextLevel += 1
			leveUp = true
			continue
		}
		if nextLevel == 1 {
			return 1, totalExp.IntPart(), nextLevelInfo.LevelExpThreshold.IntPart()
		}
		if !leveUp {
			prevLevelInfo, ok = c.levelMap[nextLevel-1]
			if !ok {
				return level, 0, 0
			}

			return level, totalExp.Sub(prevLevelInfo.LevelExpTotal).IntPart(), nextLevelInfo.LevelExpTotal.Sub(totalExp).IntPart()
		}

		return nextLevel,
			totalExp.Sub(prevLevelInfo.LevelExpTotal).IntPart(),
			nextLevelInfo.LevelExpTotal.Sub(totalExp).IntPart()
	}
}
