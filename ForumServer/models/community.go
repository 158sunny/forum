package models

import "time"

type Community struct {
	ID   int    `json:"id" db:"community_id"`
	Name string `json:"name" db:"community_name"`
}

type CommunityDetails struct {
	ID         int       `json:"id" db:"community_id"`
	Name       string    `json:"name" db:"community_name"`
	Intro      string    `json:"intro" db:"introduction"`
	CreateTime time.Time `json:"create_time" db:"create_time"`
}
