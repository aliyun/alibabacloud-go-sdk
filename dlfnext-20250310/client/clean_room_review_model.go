// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCleanRoomReview interface {
	dara.Model
	String() string
	GoString() string
	SetComment(v string) *CleanRoomReview
	GetComment() *string
	SetCreatedAt(v int64) *CleanRoomReview
	GetCreatedAt() *int64
	SetDecision(v string) *CleanRoomReview
	GetDecision() *string
	SetReviewerAlias(v string) *CleanRoomReview
	GetReviewerAlias() *string
	SetRevision(v int32) *CleanRoomReview
	GetRevision() *int32
}

type CleanRoomReview struct {
	// The approval comments or rejection reasons provided by the reviewer, up to 1,024 characters in length.
	//
	// example:
	//
	// SQL aggregation granularity and row limit validation passed
	Comment *string `json:"comment,omitempty" xml:"comment,omitempty"`
	// The time when the approval record was submitted. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1735693200000
	CreatedAt *int64 `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The approval decision made by the participant. Valid values: APPROVE (approved) and REJECT (rejected).
	//
	// example:
	//
	// APPROVE
	Decision *string `json:"decision,omitempty" xml:"decision,omitempty"`
	// The alias of the participant who submitted the approval record.
	//
	// example:
	//
	// partner_b
	ReviewerAlias *string `json:"reviewerAlias,omitempty" xml:"reviewerAlias,omitempty"`
	// The revision number of the analysis corresponding to this approval record.
	//
	// example:
	//
	// 1
	Revision *int32 `json:"revision,omitempty" xml:"revision,omitempty"`
}

func (s CleanRoomReview) String() string {
	return dara.Prettify(s)
}

func (s CleanRoomReview) GoString() string {
	return s.String()
}

func (s *CleanRoomReview) GetComment() *string {
	return s.Comment
}

func (s *CleanRoomReview) GetCreatedAt() *int64 {
	return s.CreatedAt
}

func (s *CleanRoomReview) GetDecision() *string {
	return s.Decision
}

func (s *CleanRoomReview) GetReviewerAlias() *string {
	return s.ReviewerAlias
}

func (s *CleanRoomReview) GetRevision() *int32 {
	return s.Revision
}

func (s *CleanRoomReview) SetComment(v string) *CleanRoomReview {
	s.Comment = &v
	return s
}

func (s *CleanRoomReview) SetCreatedAt(v int64) *CleanRoomReview {
	s.CreatedAt = &v
	return s
}

func (s *CleanRoomReview) SetDecision(v string) *CleanRoomReview {
	s.Decision = &v
	return s
}

func (s *CleanRoomReview) SetReviewerAlias(v string) *CleanRoomReview {
	s.ReviewerAlias = &v
	return s
}

func (s *CleanRoomReview) SetRevision(v int32) *CleanRoomReview {
	s.Revision = &v
	return s
}

func (s *CleanRoomReview) Validate() error {
	return dara.Validate(s)
}
