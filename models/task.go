package models 

type Task struct {
	ID			String  `json: "id"`
	Title       String  `json : "title"`
	Description  String `json: "description"`
	Status   String  `json: "status"`

}


