package config

import "cinema-booking-system/internal/shows"

type ScreenLayout struct {
	Rows        int
	SeatsPerRow int
}

type ScreensConfig struct {
	Layouts map[shows.Screen]ScreenLayout
}

func DefaultScreensConfig() *ScreensConfig {
	return &ScreensConfig{
		Layouts: map[shows.Screen]ScreenLayout{
			shows.SCREEN1: {
				Rows:        10,
				SeatsPerRow: 20,
			},
			shows.SCREEN2: {
				Rows:        6,
				SeatsPerRow: 15,
			},
		},
	}
}
