// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRLJobModelConfig interface {
	dara.Model
	String() string
	GoString() string
	SetName(v string) *RLJobModelConfig
	GetName() *string
	SetPath(v string) *RLJobModelConfig
	GetPath() *string
}

type RLJobModelConfig struct {
	// The model name, which must be unique within the Models list.
	//
	// This parameter is required.
	//
	// example:
	//
	// actor
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The absolute path of the model in the working container. It can be located in a DataSources mount directory or preset in the image.
	//
	// This parameter is required.
	//
	// example:
	//
	// /mnt/input/models/qwen
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
}

func (s RLJobModelConfig) String() string {
	return dara.Prettify(s)
}

func (s RLJobModelConfig) GoString() string {
	return s.String()
}

func (s *RLJobModelConfig) GetName() *string {
	return s.Name
}

func (s *RLJobModelConfig) GetPath() *string {
	return s.Path
}

func (s *RLJobModelConfig) SetName(v string) *RLJobModelConfig {
	s.Name = &v
	return s
}

func (s *RLJobModelConfig) SetPath(v string) *RLJobModelConfig {
	s.Path = &v
	return s
}

func (s *RLJobModelConfig) Validate() error {
	return dara.Validate(s)
}
