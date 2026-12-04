// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListLivyServerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetImageType(v string) *ListLivyServerRequest
	GetImageType() *string
	SetLivyConfig(v string) *ListLivyServerRequest
	GetLivyConfig() *string
	SetProjectName(v string) *ListLivyServerRequest
	GetProjectName() *string
	SetQuotaNickName(v string) *ListLivyServerRequest
	GetQuotaNickName() *string
	SetStatus(v string) *ListLivyServerRequest
	GetStatus() *string
}

type ListLivyServerRequest struct {
	// The image type used to filter Livy servers. Valid values: 7u and 8u.
	//
	// example:
	//
	// 8u
	ImageType *string `json:"imageType,omitempty" xml:"imageType,omitempty"`
	// The configuration used to filter Livy servers. Pass a JSON object string where both keys and values are strings. The system performs an exact match based on the complete configuration. The order of keys does not affect the result.
	//
	// example:
	//
	// {"livy.server.spark.total.capacity":"50"}
	LivyConfig *string `json:"livyConfig,omitempty" xml:"livyConfig,omitempty"`
	// The name of the MaxCompute project used to filter Livy servers. The system performs an exact match based on the project name.
	//
	// example:
	//
	// spark_demo_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The name of the MaxCompute compute quota used to filter Livy servers. The system performs an exact match based on the quota name.
	//
	// example:
	//
	// spark_demo_quota
	QuotaNickName *string `json:"quotaNickName,omitempty" xml:"quotaNickName,omitempty"`
	// The status used to filter Livy servers. Valid values: Waiting, Starting, Running, Restarting, Terminating, Terminated, and Failed. If you do not specify this parameter, the results are not filtered by status.
	//
	// example:
	//
	// Running
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ListLivyServerRequest) String() string {
	return dara.Prettify(s)
}

func (s ListLivyServerRequest) GoString() string {
	return s.String()
}

func (s *ListLivyServerRequest) GetImageType() *string {
	return s.ImageType
}

func (s *ListLivyServerRequest) GetLivyConfig() *string {
	return s.LivyConfig
}

func (s *ListLivyServerRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *ListLivyServerRequest) GetQuotaNickName() *string {
	return s.QuotaNickName
}

func (s *ListLivyServerRequest) GetStatus() *string {
	return s.Status
}

func (s *ListLivyServerRequest) SetImageType(v string) *ListLivyServerRequest {
	s.ImageType = &v
	return s
}

func (s *ListLivyServerRequest) SetLivyConfig(v string) *ListLivyServerRequest {
	s.LivyConfig = &v
	return s
}

func (s *ListLivyServerRequest) SetProjectName(v string) *ListLivyServerRequest {
	s.ProjectName = &v
	return s
}

func (s *ListLivyServerRequest) SetQuotaNickName(v string) *ListLivyServerRequest {
	s.QuotaNickName = &v
	return s
}

func (s *ListLivyServerRequest) SetStatus(v string) *ListLivyServerRequest {
	s.Status = &v
	return s
}

func (s *ListLivyServerRequest) Validate() error {
	return dara.Validate(s)
}
