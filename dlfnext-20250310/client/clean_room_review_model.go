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
	// 审批方填写的审批意见或拒绝原因，最长 1024 个字符。
	//
	// example:
	//
	// SQL 聚合粒度与行数上限校验通过
	Comment *string `json:"comment,omitempty" xml:"comment,omitempty"`
	// 提交该审批记录的时间，Unix 毫秒时间戳。
	//
	// example:
	//
	// 1735693200000
	CreatedAt *int64 `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// 参与方给出的审批决定，取值：APPROVE（同意）、REJECT（拒绝）。
	//
	// example:
	//
	// APPROVE
	Decision *string `json:"decision,omitempty" xml:"decision,omitempty"`
	// 提交该审批记录的参与方别名。
	//
	// example:
	//
	// partner_b
	ReviewerAlias *string `json:"reviewerAlias,omitempty" xml:"reviewerAlias,omitempty"`
	// 该审批记录对应的分析修订版本号。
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
