// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSnapshotsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListSnapshotsResponseBody
	GetCode() *string
	SetMaxResults(v int32) *ListSnapshotsResponseBody
	GetMaxResults() *int32
	SetMessage(v string) *ListSnapshotsResponseBody
	GetMessage() *string
	SetNextToken(v string) *ListSnapshotsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListSnapshotsResponseBody
	GetRequestId() *string
	SetSnapshots(v []*E2BSnapshot) *ListSnapshotsResponseBody
	GetSnapshots() []*E2BSnapshot
	SetTotalCount(v int64) *ListSnapshotsResponseBody
	GetTotalCount() *int64
}

type ListSnapshotsResponseBody struct {
	// The response code. The value is 200 if the request is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The maximum number of entries returned for the current page.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The response message. The value is success if the request is successful.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The cursor for the next page. An empty value indicates that there is no next page.
	//
	// example:
	//
	// AAAAAV3MpHK1AP0oL2eJ2pK6
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The unique identifier of the request.
	//
	// example:
	//
	// B5AD8B54-4358-5F5B-ACAA-52F2016459C6
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The list of snapshots on the current page.
	Snapshots []*E2BSnapshot `json:"snapshots" xml:"snapshots" type:"Repeated"`
	// The total number of matched entries under the current filter conditions. This field may be omitted when filtering by name.
	//
	// example:
	//
	// 12
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListSnapshotsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListSnapshotsResponseBody) GoString() string {
	return s.String()
}

func (s *ListSnapshotsResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListSnapshotsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListSnapshotsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListSnapshotsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListSnapshotsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListSnapshotsResponseBody) GetSnapshots() []*E2BSnapshot {
	return s.Snapshots
}

func (s *ListSnapshotsResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListSnapshotsResponseBody) SetCode(v string) *ListSnapshotsResponseBody {
	s.Code = &v
	return s
}

func (s *ListSnapshotsResponseBody) SetMaxResults(v int32) *ListSnapshotsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListSnapshotsResponseBody) SetMessage(v string) *ListSnapshotsResponseBody {
	s.Message = &v
	return s
}

func (s *ListSnapshotsResponseBody) SetNextToken(v string) *ListSnapshotsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListSnapshotsResponseBody) SetRequestId(v string) *ListSnapshotsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListSnapshotsResponseBody) SetSnapshots(v []*E2BSnapshot) *ListSnapshotsResponseBody {
	s.Snapshots = v
	return s
}

func (s *ListSnapshotsResponseBody) SetTotalCount(v int64) *ListSnapshotsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListSnapshotsResponseBody) Validate() error {
	if s.Snapshots != nil {
		for _, item := range s.Snapshots {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
