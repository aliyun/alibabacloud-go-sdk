// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFindingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnalyzerName(v string) *GetFindingRequest
	GetAnalyzerName() *string
	SetFindingId(v string) *GetFindingRequest
	GetFindingId() *string
}

type GetFindingRequest struct {
	// The name of the analyzer to which the finding belongs.
	//
	// This parameter is required.
	//
	// example:
	//
	// analyzer-example
	AnalyzerName *string `json:"AnalyzerName,omitempty" xml:"AnalyzerName,omitempty"`
	// The ID of the finding.
	//
	// This parameter is required.
	//
	// example:
	//
	// da167948-446e-4df8-b8cb-159a3930f148
	FindingId *string `json:"FindingId,omitempty" xml:"FindingId,omitempty"`
}

func (s GetFindingRequest) String() string {
	return dara.Prettify(s)
}

func (s GetFindingRequest) GoString() string {
	return s.String()
}

func (s *GetFindingRequest) GetAnalyzerName() *string {
	return s.AnalyzerName
}

func (s *GetFindingRequest) GetFindingId() *string {
	return s.FindingId
}

func (s *GetFindingRequest) SetAnalyzerName(v string) *GetFindingRequest {
	s.AnalyzerName = &v
	return s
}

func (s *GetFindingRequest) SetFindingId(v string) *GetFindingRequest {
	s.FindingId = &v
	return s
}

func (s *GetFindingRequest) Validate() error {
	return dara.Validate(s)
}
