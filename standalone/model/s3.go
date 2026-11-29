package model

// S3Bucket is one bucket as printed by "awsctrl -c describe -t S3"
type S3Bucket struct {
	Name    string
	Created string // RFC3339
}

// S3Object is one object as printed by "awsctrl -c describe -t S3 -b <bucket>"
type S3Object struct {
	Key          string
	Size         int64
	LastModified string // RFC3339
	StorageClass string
}
