// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRLJobCheckpointConfig interface {
	dara.Model
	String() string
	GoString() string
	SetPath(v string) *RLJobCheckpointConfig
	GetPath() *string
	SetSaveIntervalSteps(v int32) *RLJobCheckpointConfig
	GetSaveIntervalSteps() *int32
}

type RLJobCheckpointConfig struct {
	// The absolute path in the working container, which must be located in a read/write data source mount directory.
	//
	// This parameter is required.
	//
	// example:
	//
	// /mnt/output
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
	// The checkpoint save interval. A value of -1 disables this feature, and a positive integer specifies that a checkpoint is saved every N training steps.
	//
	// example:
	//
	// 10
	SaveIntervalSteps *int32 `json:"SaveIntervalSteps,omitempty" xml:"SaveIntervalSteps,omitempty"`
}

func (s RLJobCheckpointConfig) String() string {
	return dara.Prettify(s)
}

func (s RLJobCheckpointConfig) GoString() string {
	return s.String()
}

func (s *RLJobCheckpointConfig) GetPath() *string {
	return s.Path
}

func (s *RLJobCheckpointConfig) GetSaveIntervalSteps() *int32 {
	return s.SaveIntervalSteps
}

func (s *RLJobCheckpointConfig) SetPath(v string) *RLJobCheckpointConfig {
	s.Path = &v
	return s
}

func (s *RLJobCheckpointConfig) SetSaveIntervalSteps(v int32) *RLJobCheckpointConfig {
	s.SaveIntervalSteps = &v
	return s
}

func (s *RLJobCheckpointConfig) Validate() error {
	return dara.Validate(s)
}
