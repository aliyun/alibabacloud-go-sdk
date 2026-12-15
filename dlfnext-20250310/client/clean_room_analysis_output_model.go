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
	// The maximum number of rows allowed for output in a single run. The value must be a positive integer ranging from 1 to 2147483646.
	//
	// example:
	//
	// 10000
	MaxRows *int64 `json:"maxRows,omitempty" xml:"maxRows,omitempty"`
	// The name of the logical output table, which must match the regular expression [a-z][a-z0-9_]{0,127}. At runtime, a runId suffix is appended, and the data is written directly to the destination Paimon database configured by the workspace creator.
	//
	// example:
	//
	// overlap_summary
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The destination output database information frozen when the analysis version is submitted. This information is derived from the outputDestination configuration of the workspace creator and does not need to be specified when submitting an analysis request.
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
