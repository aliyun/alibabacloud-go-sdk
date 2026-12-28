// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListRLSamplesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJobId(v string) *ListRLSamplesResponseBody
	GetJobId() *string
	SetPageNumber(v int32) *ListRLSamplesResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *ListRLSamplesResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *ListRLSamplesResponseBody
	GetRequestId() *string
	SetSamples(v []*RLSample) *ListRLSamplesResponseBody
	GetSamples() []*RLSample
	SetTotalCount(v int32) *ListRLSamplesResponseBody
	GetTotalCount() *int32
}

type ListRLSamplesResponseBody struct {
	// The job ID.
	//
	// example:
	//
	// dlc5yfk7eyg95lac
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The actual page number returned. If pagination parameters are not specified, the default value 1 is used.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The actual number of entries per page returned. If pagination parameters are not specified, the default value 10 is used.
	//
	// example:
	//
	// 50
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The list of trajectories on the current page.
	Samples []*RLSample `json:"Samples,omitempty" xml:"Samples,omitempty" type:"Repeated"`
	// The total number of trajectories within the query window before pagination. If Truncated is true, this value represents a lower bound rather than the exact total.
	//
	// example:
	//
	// 21596
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListRLSamplesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListRLSamplesResponseBody) GoString() string {
	return s.String()
}

func (s *ListRLSamplesResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *ListRLSamplesResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListRLSamplesResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListRLSamplesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListRLSamplesResponseBody) GetSamples() []*RLSample {
	return s.Samples
}

func (s *ListRLSamplesResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListRLSamplesResponseBody) SetJobId(v string) *ListRLSamplesResponseBody {
	s.JobId = &v
	return s
}

func (s *ListRLSamplesResponseBody) SetPageNumber(v int32) *ListRLSamplesResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListRLSamplesResponseBody) SetPageSize(v int32) *ListRLSamplesResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListRLSamplesResponseBody) SetRequestId(v string) *ListRLSamplesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListRLSamplesResponseBody) SetSamples(v []*RLSample) *ListRLSamplesResponseBody {
	s.Samples = v
	return s
}

func (s *ListRLSamplesResponseBody) SetTotalCount(v int32) *ListRLSamplesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListRLSamplesResponseBody) Validate() error {
	if s.Samples != nil {
		for _, item := range s.Samples {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
