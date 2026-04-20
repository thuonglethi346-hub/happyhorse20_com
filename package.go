// Package pkg provides basic metadata for happyhorse20_com.
//
// Official Website: https://www.happyhorse20.com
package pkg

const Version = "0.1.0"
const Website = "https://www.happyhorse20.com"

type Info struct {
	Name        string
	Version     string
	Website     string
	Description string
}

func GetInfo() Info {
	return Info{
		Name:        "happyhorse20_com",
		Version:     Version,
		Website:     Website,
		Description: "Metadata package for https://www.happyhorse20.com.",
	}
}

func GetPlatformURL() string {
	return Website
}
