// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpListRegionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRegionList(v []*SddpListRegionResponseBodyRegionList) *SddpListRegionResponseBody
	GetRegionList() []*SddpListRegionResponseBodyRegionList
	SetRequestId(v string) *SddpListRegionResponseBody
	GetRequestId() *string
}

type SddpListRegionResponseBody struct {
	// The list of regions that contain synchronized OSS buckets.
	RegionList []*SddpListRegionResponseBodyRegionList `json:"RegionList,omitempty" xml:"RegionList,omitempty" type:"Repeated"`
	// The unique identifier of the request, which can be used to query call records.
	//
	// example:
	//
	// 7C1D2A98-8B6C-4213-9139-861EDF84EE39
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SddpListRegionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SddpListRegionResponseBody) GoString() string {
	return s.String()
}

func (s *SddpListRegionResponseBody) GetRegionList() []*SddpListRegionResponseBodyRegionList {
	return s.RegionList
}

func (s *SddpListRegionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SddpListRegionResponseBody) SetRegionList(v []*SddpListRegionResponseBodyRegionList) *SddpListRegionResponseBody {
	s.RegionList = v
	return s
}

func (s *SddpListRegionResponseBody) SetRequestId(v string) *SddpListRegionResponseBody {
	s.RequestId = &v
	return s
}

func (s *SddpListRegionResponseBody) Validate() error {
	if s.RegionList != nil {
		for _, item := range s.RegionList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SddpListRegionResponseBodyRegionList struct {
	// The number of synchronized buckets in the region.
	//
	// example:
	//
	// 12
	BucketCount *int64 `json:"BucketCount,omitempty" xml:"BucketCount,omitempty"`
	// The OSS region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The OSS region name.
	//
	// example:
	//
	// China (Hangzhou)
	RegionName *string `json:"RegionName,omitempty" xml:"RegionName,omitempty"`
}

func (s SddpListRegionResponseBodyRegionList) String() string {
	return dara.Prettify(s)
}

func (s SddpListRegionResponseBodyRegionList) GoString() string {
	return s.String()
}

func (s *SddpListRegionResponseBodyRegionList) GetBucketCount() *int64 {
	return s.BucketCount
}

func (s *SddpListRegionResponseBodyRegionList) GetRegionId() *string {
	return s.RegionId
}

func (s *SddpListRegionResponseBodyRegionList) GetRegionName() *string {
	return s.RegionName
}

func (s *SddpListRegionResponseBodyRegionList) SetBucketCount(v int64) *SddpListRegionResponseBodyRegionList {
	s.BucketCount = &v
	return s
}

func (s *SddpListRegionResponseBodyRegionList) SetRegionId(v string) *SddpListRegionResponseBodyRegionList {
	s.RegionId = &v
	return s
}

func (s *SddpListRegionResponseBodyRegionList) SetRegionName(v string) *SddpListRegionResponseBodyRegionList {
	s.RegionName = &v
	return s
}

func (s *SddpListRegionResponseBodyRegionList) Validate() error {
	return dara.Validate(s)
}
