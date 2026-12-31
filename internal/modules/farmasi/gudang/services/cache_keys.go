package services

import (
	"fmt"
	"strings"
)

const cachePrefixGudangSelectList = "farmasi:gudang:selectlist:"

func cacheKeyGudangSelectList(search string) string {
	return fmt.Sprintf("%ssearch:%s", cachePrefixGudangSelectList, strings.ToLower(strings.TrimSpace(search)))
}
