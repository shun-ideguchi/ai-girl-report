package model

import "time"

type Tag struct {
	Name string
}

type Article struct {
	ID         string
	Title      string
	Body       string
	URL        string
	Tags       []Tag
	LikesCount int
	CreatedAt  time.Time
}
