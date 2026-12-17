// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteOptimizationProjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRetainData(v bool) *DeleteOptimizationProjectRequest
	GetRetainData() *bool
}

type DeleteOptimizationProjectRequest struct {
	// Specifies whether to retain the self-managed exclusive datasets and data of the project.
	//
	// example:
	//
	// false
	RetainData *bool `json:"retainData,omitempty" xml:"retainData,omitempty"`
}

func (s DeleteOptimizationProjectRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteOptimizationProjectRequest) GoString() string {
	return s.String()
}

func (s *DeleteOptimizationProjectRequest) GetRetainData() *bool {
	return s.RetainData
}

func (s *DeleteOptimizationProjectRequest) SetRetainData(v bool) *DeleteOptimizationProjectRequest {
	s.RetainData = &v
	return s
}

func (s *DeleteOptimizationProjectRequest) Validate() error {
	return dara.Validate(s)
}
