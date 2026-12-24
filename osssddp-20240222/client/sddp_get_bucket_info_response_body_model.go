// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpGetBucketInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetBucketName(v string) *SddpGetBucketInfoResponseBody
	GetBucketName() *string
	SetRegionId(v string) *SddpGetBucketInfoResponseBody
	GetRegionId() *string
	SetRequestId(v string) *SddpGetBucketInfoResponseBody
	GetRequestId() *string
}

type SddpGetBucketInfoResponseBody struct {
	// The name of the OSS bucket.
	//
	// example:
	//
	// example-archive
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// The actual region of the bucket returned by OSS.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The unique identifier of the request. You can use this ID to query call records.
	//
	// example:
	//
	// 7C1D2A98-8B6C-4213-9139-861EDF84EE39
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SddpGetBucketInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SddpGetBucketInfoResponseBody) GoString() string {
	return s.String()
}

func (s *SddpGetBucketInfoResponseBody) GetBucketName() *string {
	return s.BucketName
}

func (s *SddpGetBucketInfoResponseBody) GetRegionId() *string {
	return s.RegionId
}

func (s *SddpGetBucketInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SddpGetBucketInfoResponseBody) SetBucketName(v string) *SddpGetBucketInfoResponseBody {
	s.BucketName = &v
	return s
}

func (s *SddpGetBucketInfoResponseBody) SetRegionId(v string) *SddpGetBucketInfoResponseBody {
	s.RegionId = &v
	return s
}

func (s *SddpGetBucketInfoResponseBody) SetRequestId(v string) *SddpGetBucketInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *SddpGetBucketInfoResponseBody) Validate() error {
	return dara.Validate(s)
}
