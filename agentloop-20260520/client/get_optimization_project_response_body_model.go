// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetOptimizationProjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetProject(v *OptimizationProject) *GetOptimizationProjectResponseBody
	GetProject() *OptimizationProject
	SetRequestId(v string) *GetOptimizationProjectResponseBody
	GetRequestId() *string
}

type GetOptimizationProjectResponseBody struct {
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

func (s GetOptimizationProjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetOptimizationProjectResponseBody) GoString() string {
	return s.String()
}

func (s *GetOptimizationProjectResponseBody) GetProject() *OptimizationProject {
	return s.Project
}

func (s *GetOptimizationProjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetOptimizationProjectResponseBody) SetProject(v *OptimizationProject) *GetOptimizationProjectResponseBody {
	s.Project = v
	return s
}

func (s *GetOptimizationProjectResponseBody) SetRequestId(v string) *GetOptimizationProjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetOptimizationProjectResponseBody) Validate() error {
	if s.Project != nil {
		if err := s.Project.Validate(); err != nil {
			return err
		}
	}
	return nil
}
