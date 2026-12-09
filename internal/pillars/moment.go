package pillars

// BirthMoment 是排盘用的出生时刻，分两套时间（各有各的用途，不能混用）：
//   - Year…Minute：真太阳时（已按“≥23 时算第二天子时”进位），用于日柱、时柱、农历日期，以及起卦、元堂等后续排盘；
//   - Jieqi*：出生的绝对时刻，以北京时间表示（节气表的时间基准），用于年柱（立春）、月柱（节令）的交接判定。
type BirthMoment struct {
	Year, Month, Day, Hour, Minute                                       int
	JieqiYear, JieqiMonth, JieqiDay, JieqiHour, JieqiMinute, JieqiSecond int
}

// MomentFromClock 两套时间相同（不做任何换算）：旧接口与古籍命例的口径。
func MomentFromClock(year, month, day, hour, minute int) BirthMoment {
	return BirthMoment{
		Year: year, Month: month, Day: day, Hour: hour, Minute: minute,
		JieqiYear: year, JieqiMonth: month, JieqiDay: day, JieqiHour: hour, JieqiMinute: minute,
	}
}
