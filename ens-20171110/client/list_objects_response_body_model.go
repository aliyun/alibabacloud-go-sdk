// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListObjectsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetBucketName(v string) *ListObjectsResponseBody
	GetBucketName() *string
	SetCommonPrefixes(v []*string) *ListObjectsResponseBody
	GetCommonPrefixes() []*string
	SetContents(v []*ListObjectsResponseBodyContents) *ListObjectsResponseBody
	GetContents() []*ListObjectsResponseBodyContents
	SetContinuationToken(v string) *ListObjectsResponseBody
	GetContinuationToken() *string
	SetDelimiter(v string) *ListObjectsResponseBody
	GetDelimiter() *string
	SetEncodingType(v string) *ListObjectsResponseBody
	GetEncodingType() *string
	SetIsTruncated(v bool) *ListObjectsResponseBody
	GetIsTruncated() *bool
	SetKeyCount(v int64) *ListObjectsResponseBody
	GetKeyCount() *int64
	SetMarker(v string) *ListObjectsResponseBody
	GetMarker() *string
	SetMaxKeys(v int64) *ListObjectsResponseBody
	GetMaxKeys() *int64
	SetNextContinuationToken(v string) *ListObjectsResponseBody
	GetNextContinuationToken() *string
	SetNextMarker(v string) *ListObjectsResponseBody
	GetNextMarker() *string
	SetPrefix(v string) *ListObjectsResponseBody
	GetPrefix() *string
	SetRequestId(v string) *ListObjectsResponseBody
	GetRequestId() *string
}

type ListObjectsResponseBody struct {
	// The name of the bucket.
	//
	// example:
	//
	// test
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// The common prefixes. If the Delimiter parameter is specified in the request, the response contains the CommonPrefixes element. This element indicates a collection of object names that share the same prefix up to the delimiter.
	CommonPrefixes []*string `json:"CommonPrefixes,omitempty" xml:"CommonPrefixes,omitempty" type:"Repeated"`
	// The list of object metadata.
	Contents []*ListObjectsResponseBodyContents `json:"Contents,omitempty" xml:"Contents,omitempty" type:"Repeated"`
	// The continuation token used for the current listing operation.
	//
	// example:
	//
	// test1.txt
	ContinuationToken *string `json:"ContinuationToken,omitempty" xml:"ContinuationToken,omitempty"`
	// The character used to group object names.
	//
	// example:
	//
	// /
	Delimiter *string `json:"Delimiter,omitempty" xml:"Delimiter,omitempty"`
	// The encoding type used in the response.
	//
	// example:
	//
	// N/A
	EncodingType *string `json:"EncodingType,omitempty" xml:"EncodingType,omitempty"`
	// Indicates whether the listing is truncated.
	//
	// - **false**: The listing is not truncated.
	//
	// - **true**: The listing is truncated.
	//
	// example:
	//
	// true
	IsTruncated *bool `json:"IsTruncated,omitempty" xml:"IsTruncated,omitempty"`
	// The number of keys returned in the current request.
	//
	// example:
	//
	// 10
	KeyCount *int64 `json:"KeyCount,omitempty" xml:"KeyCount,omitempty"`
	// The starting point for the current listing.
	//
	// example:
	//
	// ceshi.txt1617853707991
	Marker *string `json:"Marker,omitempty" xml:"Marker,omitempty"`
	// The maximum number of objects to list.
	//
	// example:
	//
	// 10
	MaxKeys *int64 `json:"MaxKeys,omitempty" xml:"MaxKeys,omitempty"`
	// The continuation token for the next listing.
	//
	// example:
	//
	// CgJiYw--
	NextContinuationToken *string `json:"NextContinuationToken,omitempty" xml:"NextContinuationToken,omitempty"`
	// The starting point for the next listing.
	//
	// example:
	//
	// ceshi.txt1617853707991
	NextMarker *string `json:"NextMarker,omitempty" xml:"NextMarker,omitempty"`
	// The prefix of the current query result.
	//
	// example:
	//
	// b
	Prefix *string `json:"Prefix,omitempty" xml:"Prefix,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 4833C4AC-9396-458C-8F25-1D701334E560
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListObjectsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListObjectsResponseBody) GoString() string {
	return s.String()
}

func (s *ListObjectsResponseBody) GetBucketName() *string {
	return s.BucketName
}

func (s *ListObjectsResponseBody) GetCommonPrefixes() []*string {
	return s.CommonPrefixes
}

func (s *ListObjectsResponseBody) GetContents() []*ListObjectsResponseBodyContents {
	return s.Contents
}

func (s *ListObjectsResponseBody) GetContinuationToken() *string {
	return s.ContinuationToken
}

func (s *ListObjectsResponseBody) GetDelimiter() *string {
	return s.Delimiter
}

func (s *ListObjectsResponseBody) GetEncodingType() *string {
	return s.EncodingType
}

func (s *ListObjectsResponseBody) GetIsTruncated() *bool {
	return s.IsTruncated
}

func (s *ListObjectsResponseBody) GetKeyCount() *int64 {
	return s.KeyCount
}

func (s *ListObjectsResponseBody) GetMarker() *string {
	return s.Marker
}

func (s *ListObjectsResponseBody) GetMaxKeys() *int64 {
	return s.MaxKeys
}

func (s *ListObjectsResponseBody) GetNextContinuationToken() *string {
	return s.NextContinuationToken
}

func (s *ListObjectsResponseBody) GetNextMarker() *string {
	return s.NextMarker
}

func (s *ListObjectsResponseBody) GetPrefix() *string {
	return s.Prefix
}

func (s *ListObjectsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListObjectsResponseBody) SetBucketName(v string) *ListObjectsResponseBody {
	s.BucketName = &v
	return s
}

func (s *ListObjectsResponseBody) SetCommonPrefixes(v []*string) *ListObjectsResponseBody {
	s.CommonPrefixes = v
	return s
}

func (s *ListObjectsResponseBody) SetContents(v []*ListObjectsResponseBodyContents) *ListObjectsResponseBody {
	s.Contents = v
	return s
}

func (s *ListObjectsResponseBody) SetContinuationToken(v string) *ListObjectsResponseBody {
	s.ContinuationToken = &v
	return s
}

func (s *ListObjectsResponseBody) SetDelimiter(v string) *ListObjectsResponseBody {
	s.Delimiter = &v
	return s
}

func (s *ListObjectsResponseBody) SetEncodingType(v string) *ListObjectsResponseBody {
	s.EncodingType = &v
	return s
}

func (s *ListObjectsResponseBody) SetIsTruncated(v bool) *ListObjectsResponseBody {
	s.IsTruncated = &v
	return s
}

func (s *ListObjectsResponseBody) SetKeyCount(v int64) *ListObjectsResponseBody {
	s.KeyCount = &v
	return s
}

func (s *ListObjectsResponseBody) SetMarker(v string) *ListObjectsResponseBody {
	s.Marker = &v
	return s
}

func (s *ListObjectsResponseBody) SetMaxKeys(v int64) *ListObjectsResponseBody {
	s.MaxKeys = &v
	return s
}

func (s *ListObjectsResponseBody) SetNextContinuationToken(v string) *ListObjectsResponseBody {
	s.NextContinuationToken = &v
	return s
}

func (s *ListObjectsResponseBody) SetNextMarker(v string) *ListObjectsResponseBody {
	s.NextMarker = &v
	return s
}

func (s *ListObjectsResponseBody) SetPrefix(v string) *ListObjectsResponseBody {
	s.Prefix = &v
	return s
}

func (s *ListObjectsResponseBody) SetRequestId(v string) *ListObjectsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListObjectsResponseBody) Validate() error {
	if s.Contents != nil {
		for _, item := range s.Contents {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListObjectsResponseBodyContents struct {
	// The ETag that is generated when the object is created to identify the object content.
	//
	// - For an object created by a PutObject request, the ETag value is the MD5 hash of the object content.
	//
	// - For an object created by other methods, the ETag value is the UUID of the object content.
	//
	// - You can use the ETag value to check whether the object content has changed. Do not use the ETag value as the MD5 hash to verify data integrity.
	//
	// example:
	//
	// 5B3C1A2E053D763E1B002CC607C5****
	ETag *string `json:"ETag,omitempty" xml:"ETag,omitempty"`
	// The name of the object.
	//
	// example:
	//
	// ceshi.txt1617853706546
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The time when the object was last modified.
	//
	// example:
	//
	// 2021-04-08T03:48:47.488Z
	LastModified *string `json:"LastModified,omitempty" xml:"LastModified,omitempty"`
	// The size of the object in bytes.
	//
	// example:
	//
	// 15
	Size *int64 `json:"Size,omitempty" xml:"Size,omitempty"`
}

func (s ListObjectsResponseBodyContents) String() string {
	return dara.Prettify(s)
}

func (s ListObjectsResponseBodyContents) GoString() string {
	return s.String()
}

func (s *ListObjectsResponseBodyContents) GetETag() *string {
	return s.ETag
}

func (s *ListObjectsResponseBodyContents) GetKey() *string {
	return s.Key
}

func (s *ListObjectsResponseBodyContents) GetLastModified() *string {
	return s.LastModified
}

func (s *ListObjectsResponseBodyContents) GetSize() *int64 {
	return s.Size
}

func (s *ListObjectsResponseBodyContents) SetETag(v string) *ListObjectsResponseBodyContents {
	s.ETag = &v
	return s
}

func (s *ListObjectsResponseBodyContents) SetKey(v string) *ListObjectsResponseBodyContents {
	s.Key = &v
	return s
}

func (s *ListObjectsResponseBodyContents) SetLastModified(v string) *ListObjectsResponseBodyContents {
	s.LastModified = &v
	return s
}

func (s *ListObjectsResponseBodyContents) SetSize(v int64) *ListObjectsResponseBodyContents {
	s.Size = &v
	return s
}

func (s *ListObjectsResponseBodyContents) Validate() error {
	return dara.Validate(s)
}
