package models

var (
	QuestionDifficultyEnum = map[string]uint8{
		"easy":   1,
		"normal": 2,
		"hard":   3,
	}

	QuestionTypeEnum = map[string]bool{
		"improvise": true,
		"attitude":  true,
		"knowledge": true,
	}
)
