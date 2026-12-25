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
	// 模型名称，在 Models 列表内唯一
	//
	// This parameter is required.
	//
	// example:
	//
	// actor
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// 工作容器内的模型绝对路径；可位于 DataSources 挂载目录内，也可由镜像预置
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
