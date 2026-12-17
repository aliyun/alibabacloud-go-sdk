// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListObjectsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBucketName(v string) *ListObjectsRequest
	GetBucketName() *string
	SetContinuationToken(v string) *ListObjectsRequest
	GetContinuationToken() *string
	SetEncodingType(v string) *ListObjectsRequest
	GetEncodingType() *string
	SetMarker(v string) *ListObjectsRequest
	GetMarker() *string
	SetMaxKeys(v int64) *ListObjectsRequest
	GetMaxKeys() *int64
	SetPrefix(v string) *ListObjectsRequest
	GetPrefix() *string
	SetStartAfter(v string) *ListObjectsRequest
	GetStartAfter() *string
}

type ListObjectsRequest struct {
	// The name of the bucket.
	//
	// This parameter is required.
	//
	// example:
	//
	// test
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// The continuation token used for listing objects. If the maximum number of objects to return is reached and the listing is not complete, the response includes NextContinuationToken as the continuation token for the next listing.
	//
	// example:
	//
	// test1.txt
	ContinuationToken *string `json:"ContinuationToken,omitempty" xml:"ContinuationToken,omitempty"`
	// The encoding type of object names in the response. Only URL encoding is supported.
	//
	// example:
	//
	// url
	EncodingType *string `json:"EncodingType,omitempty" xml:"EncodingType,omitempty"`
	// The starting point for listing objects. Objects are returned in alphabetical order starting from the marker. The marker is used to paginate results. The length of this parameter must be less than 1,024 bytes. If the marker does not exist in the list during a conditional query, the listing starts from the next object in alphabetical order after the marker.
	//
	// example:
	//
	// a
	Marker *string `json:"Marker,omitempty" xml:"Marker,omitempty"`
	// The maximum number of objects to list. Valid values: 0 to 1000. Default value: 100.
	//
	// example:
	//
	// 100
	MaxKeys *int64 `json:"MaxKeys,omitempty" xml:"MaxKeys,omitempty"`
	// The prefix that returned objects must match. When you query objects by prefix, the returned object names still include the prefix. The length of this parameter must be less than 1,000 bytes.
	//
	// example:
	//
	// b
	Prefix *string `json:"Prefix,omitempty" xml:"Prefix,omitempty"`
	// The starting point for listing objects. Objects are returned in alphabetical order starting from the specified start-after value. The start-after value is used to paginate results. The length of this parameter must be less than 1,000 bytes. If the start-after value does not exist in the list during a conditional query, the listing starts from the next object in alphabetical order after the start-after value.
	//
	// example:
	//
	// b
	StartAfter *string `json:"StartAfter,omitempty" xml:"StartAfter,omitempty"`
}

func (s ListObjectsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListObjectsRequest) GoString() string {
	return s.String()
}

func (s *ListObjectsRequest) GetBucketName() *string {
	return s.BucketName
}

func (s *ListObjectsRequest) GetContinuationToken() *string {
	return s.ContinuationToken
}

func (s *ListObjectsRequest) GetEncodingType() *string {
	return s.EncodingType
}

func (s *ListObjectsRequest) GetMarker() *string {
	return s.Marker
}

func (s *ListObjectsRequest) GetMaxKeys() *int64 {
	return s.MaxKeys
}

func (s *ListObjectsRequest) GetPrefix() *string {
	return s.Prefix
}

func (s *ListObjectsRequest) GetStartAfter() *string {
	return s.StartAfter
}

func (s *ListObjectsRequest) SetBucketName(v string) *ListObjectsRequest {
	s.BucketName = &v
	return s
}

func (s *ListObjectsRequest) SetContinuationToken(v string) *ListObjectsRequest {
	s.ContinuationToken = &v
	return s
}

func (s *ListObjectsRequest) SetEncodingType(v string) *ListObjectsRequest {
	s.EncodingType = &v
	return s
}

func (s *ListObjectsRequest) SetMarker(v string) *ListObjectsRequest {
	s.Marker = &v
	return s
}

func (s *ListObjectsRequest) SetMaxKeys(v int64) *ListObjectsRequest {
	s.MaxKeys = &v
	return s
}

func (s *ListObjectsRequest) SetPrefix(v string) *ListObjectsRequest {
	s.Prefix = &v
	return s
}

func (s *ListObjectsRequest) SetStartAfter(v string) *ListObjectsRequest {
	s.StartAfter = &v
	return s
}

func (s *ListObjectsRequest) Validate() error {
	return dara.Validate(s)
}
