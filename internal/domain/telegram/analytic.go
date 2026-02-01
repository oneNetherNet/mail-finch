package domain

type AnalyticData struct {
	AllSent       int
	AverageOpens  int
	AverageClicks float32
}

type LastMailingData struct {
	Name  string
	Opens float32
}
