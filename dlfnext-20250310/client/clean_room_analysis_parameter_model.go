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
	// 参数默认值（可选），最长 4096 个字符，须满足对应 type 的格式要求；省略时运行该分析必须显式传入该参数。
	//
	// example:
	//
	// 10
	DefaultValue *string `json:"defaultValue,omitempty" xml:"defaultValue,omitempty"`
	// 参数名，在同一分析内唯一，匹配 [A-Za-z_][A-Za-z0-9_]{0,63}。
	//
	// example:
	//
	// min_count
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// 参数数据类型，支持：STRING、INT、BIGINT、DOUBLE、BOOLEAN。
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
