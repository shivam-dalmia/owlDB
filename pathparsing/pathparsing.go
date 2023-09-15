package pathparsing

import (
	"errors"
	"net/url"
	"strings"
)

func ParsePath(pathname string) ([]string, error) {
	pathname = strings.Replace(pathname, "/", "", 1)
	slicedpath := strings.Split(pathname, "/")
	for i := range slicedpath {
		changed, err := url.PathUnescape(slicedpath[i])
		if err != nil {
			return slicedpath, errors.New("invalid path")
		}
		slicedpath[i] = changed
	}
	return slicedpath, nil
}
