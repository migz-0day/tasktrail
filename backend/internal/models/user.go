package models

import(
	"time"
)

type User struct{
	ID		  string
	FullName  string
	Email	  string
	Role	  string
	Status	  string
	CreatedAt time.Time
}



