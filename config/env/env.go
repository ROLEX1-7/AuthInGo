package config

import (
    "log"
    "os"

    "github.com/joho/godotenv"
	
)

func Load(){
	err := godotenv.Load();
	if err != nil {
		log.Fatal("Error loading .env");
	}
}

func Getstring(key string , fallback string) string{
	port:= os.Getenv(key);
	

	if port == "" {
		return fallback;
	}
	return port;
}