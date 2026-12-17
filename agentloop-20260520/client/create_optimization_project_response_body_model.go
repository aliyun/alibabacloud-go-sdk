// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateOptimizationProjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetProject(v *OptimizationProject) *CreateOptimizationProjectResponseBody
	GetProject() *OptimizationProject
	SetRequestId(v string) *CreateOptimizationProjectResponseBody
	GetRequestId() *string
}

type CreateOptimizationProjectResponseBody struct {
	// The optimization project details.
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

func (s CreateOptimizationProjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateOptimizationProjectResponseBody) GoString() string {
	return s.String()
}

func (s *CreateOptimizationProjectResponseBody) GetProject() *OptimizationProject {
	return s.Project
}

func (s *CreateOptimizationProjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateOptimizationProjectResponseBody) SetProject(v *OptimizationProject) *CreateOptimizationProjectResponseBody {
	s.Project = v
	return s
}

func (s *CreateOptimizationProjectResponseBody) SetRequestId(v string) *CreateOptimizationProjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateOptimizationProjectResponseBody) Validate() error {
	if s.Project != nil {
		if err := s.Project.Validate(); err != nil {
			return err
		}
	}
	return nil
}
