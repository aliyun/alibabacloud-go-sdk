// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCleanRoomAnalysisOutput interface {
	dara.Model
	String() string
	GoString() string
	SetMaxRows(v int64) *CleanRoomAnalysisOutput
	GetMaxRows() *int64
	SetName(v string) *CleanRoomAnalysisOutput
	GetName() *string
	SetOutputDestination(v *CleanRoomOutputDestination) *CleanRoomAnalysisOutput
	GetOutputDestination() *CleanRoomOutputDestination
}

type CleanRoomAnalysisOutput struct {
	// 单次运行允许输出的最大行数，须为正整数，范围 1 至 2147483646。
	//
	// example:
	//
	// 10000
	MaxRows *int64 `json:"maxRows,omitempty" xml:"maxRows,omitempty"`
	// 逻辑输出表名，匹配 [a-z][a-z0-9_]{0,127}；运行时附加 runId 后缀直接写入空间创建者配置的目标 Paimon 库。
	//
	// example:
	//
	// overlap_summary
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// 该分析版本提交时冻结的目标输出库信息（来自空间创建者的 outputDestination 配置），提交分析请求时无需填写。
	OutputDestination *CleanRoomOutputDestination `json:"outputDestination,omitempty" xml:"outputDestination,omitempty"`
}

func (s CleanRoomAnalysisOutput) String() string {
	return dara.Prettify(s)
}

func (s CleanRoomAnalysisOutput) GoString() string {
	return s.String()
}

func (s *CleanRoomAnalysisOutput) GetMaxRows() *int64 {
	return s.MaxRows
}

func (s *CleanRoomAnalysisOutput) GetName() *string {
	return s.Name
}

func (s *CleanRoomAnalysisOutput) GetOutputDestination() *CleanRoomOutputDestination {
	return s.OutputDestination
}

func (s *CleanRoomAnalysisOutput) SetMaxRows(v int64) *CleanRoomAnalysisOutput {
	s.MaxRows = &v
	return s
}

func (s *CleanRoomAnalysisOutput) SetName(v string) *CleanRoomAnalysisOutput {
	s.Name = &v
	return s
}

func (s *CleanRoomAnalysisOutput) SetOutputDestination(v *CleanRoomOutputDestination) *CleanRoomAnalysisOutput {
	s.OutputDestination = v
	return s
}

func (s *CleanRoomAnalysisOutput) Validate() error {
	if s.OutputDestination != nil {
		if err := s.OutputDestination.Validate(); err != nil {
			return err
		}
	}
	return nil
}
