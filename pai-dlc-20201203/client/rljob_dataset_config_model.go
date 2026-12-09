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
	// The name of the dataset, which must be unique within the Datasets list.
	//
	// This parameter is required.
	//
	// example:
	//
	// gsm8k
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The absolute path of the dataset in the worker container. The path can point to a directory or a file, and can be located in a DataSources mount directory or preset in the image.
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
