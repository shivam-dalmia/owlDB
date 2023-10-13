// This package provides functionality to parse and check
// the validity of a string containing a patht to the database.
package pathparsing

import (
	"errors"
	"net/url"
	"strings"
)

// ParsePath returns a slice containing the parsed path.
// Returns an error if the input sting is invalid based on the given
// validity conditions.
func ParsePath(pathname string) ([]string, error) {
	pathname = strings.Replace(pathname, "/", "", 1)
	slicedpath := strings.Split(pathname, "/")
	for i := range slicedpath {
		changed, err := url.PathUnescape(slicedpath[i])
		if err != nil || (slicedpath[i] == "" && i != len(slicedpath)-1) {
			return slicedpath, errors.New("invalid path")
		}
		slicedpath[i] = changed
	}
	return slicedpath, nil
}
