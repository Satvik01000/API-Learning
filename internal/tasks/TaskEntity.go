package tasks

type Task struct {
	Id          int    `json:"Id"`
	Title       string `json:"Title"`
	Description string `json:"Description"`
	Status      bool   `json:"Status"`
}