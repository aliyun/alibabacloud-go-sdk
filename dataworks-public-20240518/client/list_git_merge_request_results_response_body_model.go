// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGitMergeRequestResultsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPagingInfo(v *ListGitMergeRequestResultsResponseBodyPagingInfo) *ListGitMergeRequestResultsResponseBody
	GetPagingInfo() *ListGitMergeRequestResultsResponseBodyPagingInfo
	SetRequestId(v string) *ListGitMergeRequestResultsResponseBody
	GetRequestId() *string
}

type ListGitMergeRequestResultsResponseBody struct {
	// The pagination information.
	//
	// example:
	//
	// example
	PagingInfo *ListGitMergeRequestResultsResponseBodyPagingInfo `json:"PagingInfo,omitempty" xml:"PagingInfo,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// request-id
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListGitMergeRequestResultsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListGitMergeRequestResultsResponseBody) GoString() string {
	return s.String()
}

func (s *ListGitMergeRequestResultsResponseBody) GetPagingInfo() *ListGitMergeRequestResultsResponseBodyPagingInfo {
	return s.PagingInfo
}

func (s *ListGitMergeRequestResultsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListGitMergeRequestResultsResponseBody) SetPagingInfo(v *ListGitMergeRequestResultsResponseBodyPagingInfo) *ListGitMergeRequestResultsResponseBody {
	s.PagingInfo = v
	return s
}

func (s *ListGitMergeRequestResultsResponseBody) SetRequestId(v string) *ListGitMergeRequestResultsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListGitMergeRequestResultsResponseBody) Validate() error {
	if s.PagingInfo != nil {
		if err := s.PagingInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListGitMergeRequestResultsResponseBodyPagingInfo struct {
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 1
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The list of resources on the current page.
	//
	// example:
	//
	// example
	Results []*ListGitMergeRequestResultsResponseBodyPagingInfoResults `json:"Results,omitempty" xml:"Results,omitempty" type:"Repeated"`
	// The total number of entries.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListGitMergeRequestResultsResponseBodyPagingInfo) String() string {
	return dara.Prettify(s)
}

func (s ListGitMergeRequestResultsResponseBodyPagingInfo) GoString() string {
	return s.String()
}

func (s *ListGitMergeRequestResultsResponseBodyPagingInfo) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListGitMergeRequestResultsResponseBodyPagingInfo) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListGitMergeRequestResultsResponseBodyPagingInfo) GetResults() []*ListGitMergeRequestResultsResponseBodyPagingInfoResults {
	return s.Results
}

func (s *ListGitMergeRequestResultsResponseBodyPagingInfo) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListGitMergeRequestResultsResponseBodyPagingInfo) SetPageNumber(v int32) *ListGitMergeRequestResultsResponseBodyPagingInfo {
	s.PageNumber = &v
	return s
}

func (s *ListGitMergeRequestResultsResponseBodyPagingInfo) SetPageSize(v int32) *ListGitMergeRequestResultsResponseBodyPagingInfo {
	s.PageSize = &v
	return s
}

func (s *ListGitMergeRequestResultsResponseBodyPagingInfo) SetResults(v []*ListGitMergeRequestResultsResponseBodyPagingInfoResults) *ListGitMergeRequestResultsResponseBodyPagingInfo {
	s.Results = v
	return s
}

func (s *ListGitMergeRequestResultsResponseBodyPagingInfo) SetTotalCount(v int32) *ListGitMergeRequestResultsResponseBodyPagingInfo {
	s.TotalCount = &v
	return s
}

func (s *ListGitMergeRequestResultsResponseBodyPagingInfo) Validate() error {
	if s.Results != nil {
		for _, item := range s.Results {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListGitMergeRequestResultsResponseBodyPagingInfoResults struct {
	// The command of the node.
	//
	// example:
	//
	// example
	Command *string `json:"Command,omitempty" xml:"Command,omitempty"`
	// The reason for the failure.
	//
	// example:
	//
	// example
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The UUID of the object.
	//
	// example:
	//
	// example
	ObjectId *string `json:"ObjectId,omitempty" xml:"ObjectId,omitempty"`
	// The name of the object.
	//
	// example:
	//
	// example
	ObjectName *string `json:"ObjectName,omitempty" xml:"ObjectName,omitempty"`
	// The execution status. Valid values: Init, Running, Success, and Failure.
	//
	// example:
	//
	// example
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ListGitMergeRequestResultsResponseBodyPagingInfoResults) String() string {
	return dara.Prettify(s)
}

func (s ListGitMergeRequestResultsResponseBodyPagingInfoResults) GoString() string {
	return s.String()
}

func (s *ListGitMergeRequestResultsResponseBodyPagingInfoResults) GetCommand() *string {
	return s.Command
}

func (s *ListGitMergeRequestResultsResponseBodyPagingInfoResults) GetMessage() *string {
	return s.Message
}

func (s *ListGitMergeRequestResultsResponseBodyPagingInfoResults) GetObjectId() *string {
	return s.ObjectId
}

func (s *ListGitMergeRequestResultsResponseBodyPagingInfoResults) GetObjectName() *string {
	return s.ObjectName
}

func (s *ListGitMergeRequestResultsResponseBodyPagingInfoResults) GetStatus() *string {
	return s.Status
}

func (s *ListGitMergeRequestResultsResponseBodyPagingInfoResults) SetCommand(v string) *ListGitMergeRequestResultsResponseBodyPagingInfoResults {
	s.Command = &v
	return s
}

func (s *ListGitMergeRequestResultsResponseBodyPagingInfoResults) SetMessage(v string) *ListGitMergeRequestResultsResponseBodyPagingInfoResults {
	s.Message = &v
	return s
}

func (s *ListGitMergeRequestResultsResponseBodyPagingInfoResults) SetObjectId(v string) *ListGitMergeRequestResultsResponseBodyPagingInfoResults {
	s.ObjectId = &v
	return s
}

func (s *ListGitMergeRequestResultsResponseBodyPagingInfoResults) SetObjectName(v string) *ListGitMergeRequestResultsResponseBodyPagingInfoResults {
	s.ObjectName = &v
	return s
}

func (s *ListGitMergeRequestResultsResponseBodyPagingInfoResults) SetStatus(v string) *ListGitMergeRequestResultsResponseBodyPagingInfoResults {
	s.Status = &v
	return s
}

func (s *ListGitMergeRequestResultsResponseBodyPagingInfoResults) Validate() error {
	return dara.Validate(s)
}
