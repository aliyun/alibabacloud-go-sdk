// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateLivyServerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConfig(v map[string]*string) *CreateLivyServerRequest
	GetConfig() map[string]*string
	SetName(v string) *CreateLivyServerRequest
	GetName() *string
	SetProjectName(v string) *CreateLivyServerRequest
	GetProjectName() *string
	SetQuotaNickName(v string) *CreateLivyServerRequest
	GetQuotaNickName() *string
}

type CreateLivyServerRequest struct {
	// The runtime configuration of the Livy server. Both keys and values are strings.
	//
	// example:
	//
	// {"livy.server.spark.total.capacity":"50"}
	Config map[string]*string `json:"config,omitempty" xml:"config,omitempty"`
	// The name of the Livy server. The name must be unique within the same user and can contain letters, digits, underscores (_), and hyphens (-).
	//
	// example:
	//
	// livy-demo
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The name of the MaxCompute project to which the Livy server belongs.
	//
	// example:
	//
	// spark_demo_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The name of the MaxCompute compute quota used by the Livy server.
	//
	// example:
	//
	// spark_demo_quota
	QuotaNickName *string `json:"quotaNickName,omitempty" xml:"quotaNickName,omitempty"`
}

func (s CreateLivyServerRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateLivyServerRequest) GoString() string {
	return s.String()
}

func (s *CreateLivyServerRequest) GetConfig() map[string]*string {
	return s.Config
}

func (s *CreateLivyServerRequest) GetName() *string {
	return s.Name
}

func (s *CreateLivyServerRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *CreateLivyServerRequest) GetQuotaNickName() *string {
	return s.QuotaNickName
}

func (s *CreateLivyServerRequest) SetConfig(v map[string]*string) *CreateLivyServerRequest {
	s.Config = v
	return s
}

func (s *CreateLivyServerRequest) SetName(v string) *CreateLivyServerRequest {
	s.Name = &v
	return s
}

func (s *CreateLivyServerRequest) SetProjectName(v string) *CreateLivyServerRequest {
	s.ProjectName = &v
	return s
}

func (s *CreateLivyServerRequest) SetQuotaNickName(v string) *CreateLivyServerRequest {
	s.QuotaNickName = &v
	return s
}

func (s *CreateLivyServerRequest) Validate() error {
	return dara.Validate(s)
}
