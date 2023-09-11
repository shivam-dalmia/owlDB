package pathparsing

import (
	"net/url"
	"strings"
	"errors"
)

func ParsePath(pathname string) ([]string, error) {
	pathname = strings.Replace(pathname, "/", "", 1)
	slicedpath := strings.Split(pathname, "/")
	for i := range slicedpath {
		changed, err := url.PathUnescape(slicedpath[i])
		if err != nil {
			return slicedpath, errors.New("Invalid Path")
		}
		slicedpath[i] = changed
	}
	return slicedpath, nil
}
