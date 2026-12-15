// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartResourceScanRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnalyzerName(v string) *StartResourceScanRequest
	GetAnalyzerName() *string
	SetResourceArn(v string) *StartResourceScanRequest
	GetResourceArn() *string
}

type StartResourceScanRequest struct {
	// The name of the analyzer.
	//
	// This parameter is required.
	//
	// example:
	//
	// MyAnalyzer
	AnalyzerName *string `json:"AnalyzerName,omitempty" xml:"AnalyzerName,omitempty"`
	// The ARN of the resource to scan.
	//
	// This parameter is required.
	//
	// example:
	//
	// acs:oss:oss-cn-hangzhou:1234567890:my-bucket
	ResourceArn *string `json:"ResourceArn,omitempty" xml:"ResourceArn,omitempty"`
}

func (s StartResourceScanRequest) String() string {
	return dara.Prettify(s)
}

func (s StartResourceScanRequest) GoString() string {
	return s.String()
}

func (s *StartResourceScanRequest) GetAnalyzerName() *string {
	return s.AnalyzerName
}

func (s *StartResourceScanRequest) GetResourceArn() *string {
	return s.ResourceArn
}

func (s *StartResourceScanRequest) SetAnalyzerName(v string) *StartResourceScanRequest {
	s.AnalyzerName = &v
	return s
}

func (s *StartResourceScanRequest) SetResourceArn(v string) *StartResourceScanRequest {
	s.ResourceArn = &v
	return s
}

func (s *StartResourceScanRequest) Validate() error {
	return dara.Validate(s)
}
