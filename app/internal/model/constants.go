package model

const (
	StaticOtpCode = "11111"
	MaxTourCount  = 2
)

type STTResponse struct {
	ID         int     `json:"id"`
	Gender     *string `json:"gender"`
	Title      *string `json:"title"`
	Transcript string  `json:"transcript"`
	AudioURL   string  `json:"audio_url"`
}

type STTErrorResponse struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
}
