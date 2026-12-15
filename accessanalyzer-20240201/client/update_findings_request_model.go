// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateFindingsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnalyzerName(v string) *UpdateFindingsRequest
	GetAnalyzerName() *string
	SetFindingIds(v []*string) *UpdateFindingsRequest
	GetFindingIds() []*string
	SetResourceArn(v string) *UpdateFindingsRequest
	GetResourceArn() *string
	SetStatus(v string) *UpdateFindingsRequest
	GetStatus() *string
}

type UpdateFindingsRequest struct {
	// The analyzer name.
	//
	// This parameter is required.
	//
	// example:
	//
	// MyAnalyzer
	AnalyzerName *string `json:"AnalyzerName,omitempty" xml:"AnalyzerName,omitempty"`
	// The list of finding IDs to update.
	FindingIds []*string `json:"FindingIds,omitempty" xml:"FindingIds,omitempty" type:"Repeated"`
	// Updates the status of all findings under the specified resource by resource ARN.
	//
	// example:
	//
	// acs:oss:oss-cn-hangzhou:1234567890:my-bucket
	ResourceArn *string `json:"ResourceArn,omitempty" xml:"ResourceArn,omitempty"`
	// The target status to update to.
	//
	// This parameter is required.
	//
	// example:
	//
	// Archived
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s UpdateFindingsRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateFindingsRequest) GoString() string {
	return s.String()
}

func (s *UpdateFindingsRequest) GetAnalyzerName() *string {
	return s.AnalyzerName
}

func (s *UpdateFindingsRequest) GetFindingIds() []*string {
	return s.FindingIds
}

func (s *UpdateFindingsRequest) GetResourceArn() *string {
	return s.ResourceArn
}

func (s *UpdateFindingsRequest) GetStatus() *string {
	return s.Status
}

func (s *UpdateFindingsRequest) SetAnalyzerName(v string) *UpdateFindingsRequest {
	s.AnalyzerName = &v
	return s
}

func (s *UpdateFindingsRequest) SetFindingIds(v []*string) *UpdateFindingsRequest {
	s.FindingIds = v
	return s
}

func (s *UpdateFindingsRequest) SetResourceArn(v string) *UpdateFindingsRequest {
	s.ResourceArn = &v
	return s
}

func (s *UpdateFindingsRequest) SetStatus(v string) *UpdateFindingsRequest {
	s.Status = &v
	return s
}

func (s *UpdateFindingsRequest) Validate() error {
	return dara.Validate(s)
}
