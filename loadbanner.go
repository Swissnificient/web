package main

import (
	"errors"
	"os"
	"strings"
)

func LoadBanner(file string) (map[rune][]string, error) {
	data, err := os.ReadFile("banners/" + file + ".txt")
	if err != nil {
		return nil, errors.New("error reading file")
	}
	split := strings.Split(string(data), "\n")

	bannerMap := make(map[rune][]string)

	for i := rune(32); i < 126; i++ {
		start := (int(i) - 32) * 9
		bannerMap[i] = split[start+1 : start+9]
	}
	return bannerMap, nil
}
