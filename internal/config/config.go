package config

import (
	"log"

	"github.com/joho/godotenv"
)

func LoadEnvConfig() {

	if err := godotenv.Load("../../.env"); err != nil {
		log.Println("unable to load the configuration")
		log.Println(err)
	}

}
