// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyNisTrafficAnalyzerDataMappingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMappingId(v string) *ModifyNisTrafficAnalyzerDataMappingRequest
	GetMappingId() *string
	SetMappingName(v string) *ModifyNisTrafficAnalyzerDataMappingRequest
	GetMappingName() *string
}

type ModifyNisTrafficAnalyzerDataMappingRequest struct {
	// The ID of the data source mapping to be modified. You can obtain the ID by calling ListNisTrafficAnalyzerDataMappings.
	//
	// This parameter is required.
	//
	// example:
	//
	// dm-1234567890abcdef****
	MappingId *string `json:"MappingId,omitempty" xml:"MappingId,omitempty"`
	// The new name of the mapping. If this parameter is omitted, is an empty string, or contains only whitespace characters, the original name remains unchanged. You cannot use these values to clear the name.
	//
	// example:
	//
	// vpc-flowlog-production
	MappingName *string `json:"MappingName,omitempty" xml:"MappingName,omitempty"`
}

func (s ModifyNisTrafficAnalyzerDataMappingRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyNisTrafficAnalyzerDataMappingRequest) GoString() string {
	return s.String()
}

func (s *ModifyNisTrafficAnalyzerDataMappingRequest) GetMappingId() *string {
	return s.MappingId
}

func (s *ModifyNisTrafficAnalyzerDataMappingRequest) GetMappingName() *string {
	return s.MappingName
}

func (s *ModifyNisTrafficAnalyzerDataMappingRequest) SetMappingId(v string) *ModifyNisTrafficAnalyzerDataMappingRequest {
	s.MappingId = &v
	return s
}

func (s *ModifyNisTrafficAnalyzerDataMappingRequest) SetMappingName(v string) *ModifyNisTrafficAnalyzerDataMappingRequest {
	s.MappingName = &v
	return s
}

func (s *ModifyNisTrafficAnalyzerDataMappingRequest) Validate() error {
	return dara.Validate(s)
}
