// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCleanRoomAnalysisParameter interface {
	dara.Model
	String() string
	GoString() string
	SetDefaultValue(v string) *CleanRoomAnalysisParameter
	GetDefaultValue() *string
	SetName(v string) *CleanRoomAnalysisParameter
	GetName() *string
	SetType(v string) *CleanRoomAnalysisParameter
	GetType() *string
}

type CleanRoomAnalysisParameter struct {
	// The default value of the parameter. This value is optional, can be up to 4,096 characters in length, and must meet the format requirements of the corresponding data type. If omitted, the parameter must be explicitly provided when running the analysis.
	//
	// example:
	//
	// 10
	DefaultValue *string `json:"defaultValue,omitempty" xml:"defaultValue,omitempty"`
	// The parameter name. It must be unique within the same analysis and match the pattern [A-Za-z_][A-Za-z0-9_]{0,63}.
	//
	// example:
	//
	// min_count
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The data type of the parameter. Valid values: STRING, INT, BIGINT, DOUBLE, and BOOLEAN.
	//
	// example:
	//
	// INT
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CleanRoomAnalysisParameter) String() string {
	return dara.Prettify(s)
}

func (s CleanRoomAnalysisParameter) GoString() string {
	return s.String()
}

func (s *CleanRoomAnalysisParameter) GetDefaultValue() *string {
	return s.DefaultValue
}

func (s *CleanRoomAnalysisParameter) GetName() *string {
	return s.Name
}

func (s *CleanRoomAnalysisParameter) GetType() *string {
	return s.Type
}

func (s *CleanRoomAnalysisParameter) SetDefaultValue(v string) *CleanRoomAnalysisParameter {
	s.DefaultValue = &v
	return s
}

func (s *CleanRoomAnalysisParameter) SetName(v string) *CleanRoomAnalysisParameter {
	s.Name = &v
	return s
}

func (s *CleanRoomAnalysisParameter) SetType(v string) *CleanRoomAnalysisParameter {
	s.Type = &v
	return s
}

func (s *CleanRoomAnalysisParameter) Validate() error {
	return dara.Validate(s)
}
