// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAnalyzedResourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnalyzerName(v string) *GetAnalyzedResourceRequest
	GetAnalyzerName() *string
	SetResourceArn(v string) *GetAnalyzedResourceRequest
	GetResourceArn() *string
}

type GetAnalyzedResourceRequest struct {
	// The analyzer name.
	//
	// This parameter is required.
	//
	// example:
	//
	// MyAnalyzer
	AnalyzerName *string `json:"AnalyzerName,omitempty" xml:"AnalyzerName,omitempty"`
	// The resource ARN.
	//
	// This parameter is required.
	//
	// example:
	//
	// acs:ram::1944809621972557:role/testrole
	ResourceArn *string `json:"ResourceArn,omitempty" xml:"ResourceArn,omitempty"`
}

func (s GetAnalyzedResourceRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAnalyzedResourceRequest) GoString() string {
	return s.String()
}

func (s *GetAnalyzedResourceRequest) GetAnalyzerName() *string {
	return s.AnalyzerName
}

func (s *GetAnalyzedResourceRequest) GetResourceArn() *string {
	return s.ResourceArn
}

func (s *GetAnalyzedResourceRequest) SetAnalyzerName(v string) *GetAnalyzedResourceRequest {
	s.AnalyzerName = &v
	return s
}

func (s *GetAnalyzedResourceRequest) SetResourceArn(v string) *GetAnalyzedResourceRequest {
	s.ResourceArn = &v
	return s
}

func (s *GetAnalyzedResourceRequest) Validate() error {
	return dara.Validate(s)
}
