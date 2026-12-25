// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRLJobDatasetConfig interface {
	dara.Model
	String() string
	GoString() string
	SetName(v string) *RLJobDatasetConfig
	GetName() *string
	SetPath(v string) *RLJobDatasetConfig
	GetPath() *string
}

type RLJobDatasetConfig struct {
	// 数据集名称，在 Datasets 列表内唯一
	//
	// This parameter is required.
	//
	// example:
	//
	// gsm8k
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// 工作容器内的数据集绝对路径；可指向目录或文件，可位于 DataSources 挂载目录内，也可由镜像预置
	//
	// This parameter is required.
	//
	// example:
	//
	// /mnt/input/gsm8k
	Path *string `json:"Path,omitempty" xml:"Path,omitempty"`
}

func (s RLJobDatasetConfig) String() string {
	return dara.Prettify(s)
}

func (s RLJobDatasetConfig) GoString() string {
	return s.String()
}

func (s *RLJobDatasetConfig) GetName() *string {
	return s.Name
}

func (s *RLJobDatasetConfig) GetPath() *string {
	return s.Path
}

func (s *RLJobDatasetConfig) SetName(v string) *RLJobDatasetConfig {
	s.Name = &v
	return s
}

func (s *RLJobDatasetConfig) SetPath(v string) *RLJobDatasetConfig {
	s.Path = &v
	return s
}

func (s *RLJobDatasetConfig) Validate() error {
	return dara.Validate(s)
}
