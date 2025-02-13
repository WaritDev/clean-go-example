package utils

import "strings"

// extract bucket name and object name from s3 object path 'bucket-name/object-name'
func ExtractS3ObjectInfo(in string) (bucketName, objectName string) {
	// split by '/'
	s := strings.Split(in, "/")
	// bucket name is the first element
	bucketName = s[0]
	// object name is the rest
	objectName = strings.Join(s[1:], "/")
	return
}
