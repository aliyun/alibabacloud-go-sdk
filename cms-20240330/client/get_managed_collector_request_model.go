// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetManagedCollectorRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIncludeConfig(v bool) *GetManagedCollectorRequest
	GetIncludeConfig() *bool
}

type GetManagedCollectorRequest struct {
	// Specifies whether to return the effective native YAML configuration. If set to true, the collector.configYaml field is returned. Default value: false, which indicates that the configuration body is not returned.
	//
	// example:
	//
	// true
	IncludeConfig *bool `json:"includeConfig,omitempty" xml:"includeConfig,omitempty"`
}

func (s GetManagedCollectorRequest) String() string {
	return dara.Prettify(s)
}

func (s GetManagedCollectorRequest) GoString() string {
	return s.String()
}

func (s *GetManagedCollectorRequest) GetIncludeConfig() *bool {
	return s.IncludeConfig
}

func (s *GetManagedCollectorRequest) SetIncludeConfig(v bool) *GetManagedCollectorRequest {
	s.IncludeConfig = &v
	return s
}

func (s *GetManagedCollectorRequest) Validate() error {
	return dara.Validate(s)
}
