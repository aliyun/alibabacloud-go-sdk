// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAnalyzerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAnalyzerName(v string) *GetAnalyzerRequest
	GetAnalyzerName() *string
}

type GetAnalyzerRequest struct {
	// The Analyzer name.
	//
	// This parameter is required.
	//
	// example:
	//
	// analyzer1
	AnalyzerName *string `json:"AnalyzerName,omitempty" xml:"AnalyzerName,omitempty"`
}

func (s GetAnalyzerRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAnalyzerRequest) GoString() string {
	return s.String()
}

func (s *GetAnalyzerRequest) GetAnalyzerName() *string {
	return s.AnalyzerName
}

func (s *GetAnalyzerRequest) SetAnalyzerName(v string) *GetAnalyzerRequest {
	s.AnalyzerName = &v
	return s
}

func (s *GetAnalyzerRequest) Validate() error {
	return dara.Validate(s)
}
