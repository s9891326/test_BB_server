package general

type SysVipNumerical struct {
	VipLevel            int32
	VipUpLevelRequire   int32
	VipKeepLevelRequire int32
}

func (SysVipNumerical) TableName() string {
	return "sys_vip_numerical"
}

func (SysVipNumerical) GetHardCodeVipNumerical() []SysVipNumerical {
	return []SysVipNumerical{
		{VipLevel: 0, VipUpLevelRequire: 0, VipKeepLevelRequire: 0},
		{VipLevel: 1, VipUpLevelRequire: 800, VipKeepLevelRequire: 500},
		{VipLevel: 2, VipUpLevelRequire: 6800, VipKeepLevelRequire: 4100},
		{VipLevel: 3, VipUpLevelRequire: 27000, VipKeepLevelRequire: 11000},
		{VipLevel: 4, VipUpLevelRequire: 68000, VipKeepLevelRequire: 16400},
		{VipLevel: 5, VipUpLevelRequire: 163000, VipKeepLevelRequire: 34000},
		{VipLevel: 6, VipUpLevelRequire: 410000, VipKeepLevelRequire: 82000},
		{VipLevel: 7, VipUpLevelRequire: 982000, VipKeepLevelRequire: 246000},
		{VipLevel: 8, VipUpLevelRequire: 2729000, VipKeepLevelRequire: 1100000},
		{VipLevel: 9, VipUpLevelRequire: 8186000, VipKeepLevelRequire: 3400000},
		{VipLevel: 10, VipUpLevelRequire: 24560000, VipKeepLevelRequire: 6800000},
	}
}
