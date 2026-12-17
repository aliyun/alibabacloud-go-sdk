// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListFeedbackResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetFeedbacks(v []*ListFeedbackResponseBodyFeedbacks) *ListFeedbackResponseBody
	GetFeedbacks() []*ListFeedbackResponseBodyFeedbacks
	SetPageInfo(v *ListFeedbackResponseBodyPageInfo) *ListFeedbackResponseBody
	GetPageInfo() *ListFeedbackResponseBodyPageInfo
	SetRequestId(v string) *ListFeedbackResponseBody
	GetRequestId() *string
}

type ListFeedbackResponseBody struct {
	// The list of feedback tickets.
	Feedbacks []*ListFeedbackResponseBodyFeedbacks `json:"Feedbacks,omitempty" xml:"Feedbacks,omitempty" type:"Repeated"`
	// The pagination information of the query results.
	PageInfo *ListFeedbackResponseBodyPageInfo `json:"PageInfo,omitempty" xml:"PageInfo,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// A0A81C3B-96DB-51D3-A8EE-31AF3209DD58
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListFeedbackResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListFeedbackResponseBody) GoString() string {
	return s.String()
}

func (s *ListFeedbackResponseBody) GetFeedbacks() []*ListFeedbackResponseBodyFeedbacks {
	return s.Feedbacks
}

func (s *ListFeedbackResponseBody) GetPageInfo() *ListFeedbackResponseBodyPageInfo {
	return s.PageInfo
}

func (s *ListFeedbackResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListFeedbackResponseBody) SetFeedbacks(v []*ListFeedbackResponseBodyFeedbacks) *ListFeedbackResponseBody {
	s.Feedbacks = v
	return s
}

func (s *ListFeedbackResponseBody) SetPageInfo(v *ListFeedbackResponseBodyPageInfo) *ListFeedbackResponseBody {
	s.PageInfo = v
	return s
}

func (s *ListFeedbackResponseBody) SetRequestId(v string) *ListFeedbackResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListFeedbackResponseBody) Validate() error {
	if s.Feedbacks != nil {
		for _, item := range s.Feedbacks {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PageInfo != nil {
		if err := s.PageInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListFeedbackResponseBodyFeedbacks struct {
	// The time when the feedback ticket was created. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1773215949000
	CreateTime *int64 `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The ID of the feedback ticket.
	//
	// example:
	//
	// 818a1fa5-42d8-48d8-8a24-8d67ed9e****
	FeedbackId *string `json:"FeedbackId,omitempty" xml:"FeedbackId,omitempty"`
	// Specifies whether the ticket is read. Valid values:
	//
	// - **1**: Unread.
	//
	// - **2**: Read.
	//
	// example:
	//
	// 1
	ReadStatus *int32 `json:"ReadStatus,omitempty" xml:"ReadStatus,omitempty"`
	// The reply message for the feedback ticket.
	//
	// example:
	//
	// Thank you for your suggestion! The requested field has been published.
	ResultUserMessage *string `json:"ResultUserMessage,omitempty" xml:"ResultUserMessage,omitempty"`
	// The status of the feedback ticket. Valid values:
	//
	// - **1**: Processing.
	//
	// - **2**: Accepted.
	//
	// - **3**: Rejected.
	//
	// example:
	//
	// 1
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
	// The feedback content.
	//
	// example:
	//
	// The \"field\" field needs to be made accessible.
	UserContent *string `json:"UserContent,omitempty" xml:"UserContent,omitempty"`
}

func (s ListFeedbackResponseBodyFeedbacks) String() string {
	return dara.Prettify(s)
}

func (s ListFeedbackResponseBodyFeedbacks) GoString() string {
	return s.String()
}

func (s *ListFeedbackResponseBodyFeedbacks) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *ListFeedbackResponseBodyFeedbacks) GetFeedbackId() *string {
	return s.FeedbackId
}

func (s *ListFeedbackResponseBodyFeedbacks) GetReadStatus() *int32 {
	return s.ReadStatus
}

func (s *ListFeedbackResponseBodyFeedbacks) GetResultUserMessage() *string {
	return s.ResultUserMessage
}

func (s *ListFeedbackResponseBodyFeedbacks) GetStatus() *int32 {
	return s.Status
}

func (s *ListFeedbackResponseBodyFeedbacks) GetUserContent() *string {
	return s.UserContent
}

func (s *ListFeedbackResponseBodyFeedbacks) SetCreateTime(v int64) *ListFeedbackResponseBodyFeedbacks {
	s.CreateTime = &v
	return s
}

func (s *ListFeedbackResponseBodyFeedbacks) SetFeedbackId(v string) *ListFeedbackResponseBodyFeedbacks {
	s.FeedbackId = &v
	return s
}

func (s *ListFeedbackResponseBodyFeedbacks) SetReadStatus(v int32) *ListFeedbackResponseBodyFeedbacks {
	s.ReadStatus = &v
	return s
}

func (s *ListFeedbackResponseBodyFeedbacks) SetResultUserMessage(v string) *ListFeedbackResponseBodyFeedbacks {
	s.ResultUserMessage = &v
	return s
}

func (s *ListFeedbackResponseBodyFeedbacks) SetStatus(v int32) *ListFeedbackResponseBodyFeedbacks {
	s.Status = &v
	return s
}

func (s *ListFeedbackResponseBodyFeedbacks) SetUserContent(v string) *ListFeedbackResponseBodyFeedbacks {
	s.UserContent = &v
	return s
}

func (s *ListFeedbackResponseBodyFeedbacks) Validate() error {
	return dara.Validate(s)
}

type ListFeedbackResponseBodyPageInfo struct {
	// The number of entries on the current page.
	//
	// example:
	//
	// 4
	Count *int32 `json:"Count,omitempty" xml:"Count,omitempty"`
	// The page number of the current page displayed in a paged query when using paging.
	//
	// > This parameter is not returned if **UseNextToken*	- is set to **true**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The number of entries returned per page.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The NextToken value returned when the NextToken method is used.
	//
	// > This parameter is returned only when the NextToken method is used. If this parameter is empty, no more data is available.
	//
	// example:
	//
	// AAAAAWWsWaKf+JGhJQiSgFAWTx8=
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The total number of entries returned.
	//
	// example:
	//
	// 27
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListFeedbackResponseBodyPageInfo) String() string {
	return dara.Prettify(s)
}

func (s ListFeedbackResponseBodyPageInfo) GoString() string {
	return s.String()
}

func (s *ListFeedbackResponseBodyPageInfo) GetCount() *int32 {
	return s.Count
}

func (s *ListFeedbackResponseBodyPageInfo) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListFeedbackResponseBodyPageInfo) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListFeedbackResponseBodyPageInfo) GetNextToken() *string {
	return s.NextToken
}

func (s *ListFeedbackResponseBodyPageInfo) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListFeedbackResponseBodyPageInfo) SetCount(v int32) *ListFeedbackResponseBodyPageInfo {
	s.Count = &v
	return s
}

func (s *ListFeedbackResponseBodyPageInfo) SetCurrentPage(v int32) *ListFeedbackResponseBodyPageInfo {
	s.CurrentPage = &v
	return s
}

func (s *ListFeedbackResponseBodyPageInfo) SetMaxResults(v int32) *ListFeedbackResponseBodyPageInfo {
	s.MaxResults = &v
	return s
}

func (s *ListFeedbackResponseBodyPageInfo) SetNextToken(v string) *ListFeedbackResponseBodyPageInfo {
	s.NextToken = &v
	return s
}

func (s *ListFeedbackResponseBodyPageInfo) SetTotalCount(v int32) *ListFeedbackResponseBodyPageInfo {
	s.TotalCount = &v
	return s
}

func (s *ListFeedbackResponseBodyPageInfo) Validate() error {
	return dara.Validate(s)
}
