// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveNisTrafficAnalyzerDataMappingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDryRun(v bool) *RemoveNisTrafficAnalyzerDataMappingRequest
	GetDryRun() *bool
	SetMappingId(v string) *RemoveNisTrafficAnalyzerDataMappingRequest
	GetMappingId() *string
}

type RemoveNisTrafficAnalyzerDataMappingRequest struct {
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// example:
	//
	// dm-1234567890abcdef****
	MappingId *string `json:"MappingId,omitempty" xml:"MappingId,omitempty"`
}

func (s RemoveNisTrafficAnalyzerDataMappingRequest) String() string {
	return dara.Prettify(s)
}

func (s RemoveNisTrafficAnalyzerDataMappingRequest) GoString() string {
	return s.String()
}

func (s *RemoveNisTrafficAnalyzerDataMappingRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *RemoveNisTrafficAnalyzerDataMappingRequest) GetMappingId() *string {
	return s.MappingId
}

func (s *RemoveNisTrafficAnalyzerDataMappingRequest) SetDryRun(v bool) *RemoveNisTrafficAnalyzerDataMappingRequest {
	s.DryRun = &v
	return s
}

func (s *RemoveNisTrafficAnalyzerDataMappingRequest) SetMappingId(v string) *RemoveNisTrafficAnalyzerDataMappingRequest {
	s.MappingId = &v
	return s
}

func (s *RemoveNisTrafficAnalyzerDataMappingRequest) Validate() error {
	return dara.Validate(s)
}
