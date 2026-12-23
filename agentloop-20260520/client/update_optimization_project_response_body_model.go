// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateOptimizationProjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetProject(v *OptimizationProject) *UpdateOptimizationProjectResponseBody
	GetProject() *OptimizationProject
	SetRequestId(v string) *UpdateOptimizationProjectResponseBody
	GetRequestId() *string
}

type UpdateOptimizationProjectResponseBody struct {
	// The details of the optimization project.
	//
	// example:
	//
	// {"projectName":"dingtalk-qa","status":"Active"}
	Project *OptimizationProject `json:"project,omitempty" xml:"project,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 9ACFB10A-1B2C-3D4E-5F6A-7B8C9D0E1F2A
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UpdateOptimizationProjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateOptimizationProjectResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateOptimizationProjectResponseBody) GetProject() *OptimizationProject {
	return s.Project
}

func (s *UpdateOptimizationProjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateOptimizationProjectResponseBody) SetProject(v *OptimizationProject) *UpdateOptimizationProjectResponseBody {
	s.Project = v
	return s
}

func (s *UpdateOptimizationProjectResponseBody) SetRequestId(v string) *UpdateOptimizationProjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateOptimizationProjectResponseBody) Validate() error {
	if s.Project != nil {
		if err := s.Project.Validate(); err != nil {
			return err
		}
	}
	return nil
}
