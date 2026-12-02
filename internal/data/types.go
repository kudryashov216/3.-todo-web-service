package data

type AnswerReq struct {
	Status Status
	Data   any
}

type Status struct {
	Status  int
	Message string
}
