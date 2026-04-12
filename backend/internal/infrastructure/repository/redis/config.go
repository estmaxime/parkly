package redis

import "time"

type TTL struct {
	User         time.Duration `yaml:"user"          json:"user"          env:"REDIS_TTL_USER"          env-default:"24h"  validate:"required,min=1s,max=168h"`
	Parking      time.Duration `yaml:"parking"       json:"parking"       env:"REDIS_TTL_PARKING"       env-default:"24h"  validate:"required,min=1s,max=168h"`
	ParkingPhoto time.Duration `yaml:"parking_photo" json:"parking_photo" env:"REDIS_TTL_PARKING_PHOTO" env-default:"168h" validate:"required,min=1s,max=168h"`
	Review       time.Duration `yaml:"review"        json:"review"        env:"REDIS_TTL_REVIEW"        env-default:"168h" validate:"required,min=1s,max=168h"`
	Booking      time.Duration `yaml:"booking"       json:"booking"       env:"REDIS_TTL_BOOKING"       env-default:"24h"  validate:"required,min=1s,max=168h"`
	Conversation time.Duration `yaml:"conversation"  json:"conversation"  env:"REDIS_TTL_CONVERSATION"  env-default:"1h"   validate:"required,min=1s,max=168h"`
	Message      time.Duration `yaml:"message"       json:"message"       env:"REDIS_TTL_MESSAGE"       env-default:"30m"  validate:"required,min=1s,max=168h"`
}
