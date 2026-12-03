// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCloseFeedbackIssueRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCloseReason(v string) *CloseFeedbackIssueRequest
	GetCloseReason() *string
	SetIssueId(v int64) *CloseFeedbackIssueRequest
	GetIssueId() *int64
}

type CloseFeedbackIssueRequest struct {
	// The reason for closing the feedback issue.
	//
	// example:
	//
	// The issue has been resolved
	CloseReason *string `json:"CloseReason,omitempty" xml:"CloseReason,omitempty"`
	// The ID of the feedback issue to be closed.
	//
	// example:
	//
	// 12345
	IssueId *int64 `json:"IssueId,omitempty" xml:"IssueId,omitempty"`
}

func (s CloseFeedbackIssueRequest) String() string {
	return dara.Prettify(s)
}

func (s CloseFeedbackIssueRequest) GoString() string {
	return s.String()
}

func (s *CloseFeedbackIssueRequest) GetCloseReason() *string {
	return s.CloseReason
}

func (s *CloseFeedbackIssueRequest) GetIssueId() *int64 {
	return s.IssueId
}

func (s *CloseFeedbackIssueRequest) SetCloseReason(v string) *CloseFeedbackIssueRequest {
	s.CloseReason = &v
	return s
}

func (s *CloseFeedbackIssueRequest) SetIssueId(v int64) *CloseFeedbackIssueRequest {
	s.IssueId = &v
	return s
}

func (s *CloseFeedbackIssueRequest) Validate() error {
	return dara.Validate(s)
}
