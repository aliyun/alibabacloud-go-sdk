// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSparkSessionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLivyConfig(v map[string]*string) *CreateSparkSessionRequest
	GetLivyConfig() map[string]*string
	SetLivyName(v string) *CreateSparkSessionRequest
	GetLivyName() *string
	SetProjectName(v string) *CreateSparkSessionRequest
	GetProjectName() *string
	SetQuotaNickName(v string) *CreateSparkSessionRequest
	GetQuotaNickName() *string
	SetSparkConfig(v string) *CreateSparkSessionRequest
	GetSparkConfig() *string
}

type CreateSparkSessionRequest struct {
	// The Livy server configuration used to match or create a Livy server. Both keys and values are strings.
	//
	// example:
	//
	// {"livy.server.spark.total.capacity":"50"}
	LivyConfig map[string]*string `json:"livyConfig,omitempty" xml:"livyConfig,omitempty"`
	// The name of the Livy server to reuse. If omitted, the service matches a server from the pool and creates one if necessary.
	//
	// example:
	//
	// livy-demo
	LivyName *string `json:"livyName,omitempty" xml:"livyName,omitempty"`
	// The name of the MaxCompute project where the Spark session is created.
	//
	// example:
	//
	// spark_demo_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The name of the MaxCompute compute quota used by the session. If a Livy server is specified, the quota must match the quota of the Livy server.
	//
	// example:
	//
	// spark_demo_quota
	QuotaNickName *string `json:"quotaNickName,omitempty" xml:"quotaNickName,omitempty"`
	// The Spark session configuration, passed as a Base64-encoded string of a JSON object. The example configures two executors.
	//
	// example:
	//
	// eyJzcGFyay5leGVjdXRvci5pbnN0YW5jZXMiOiIyIn0=
	SparkConfig *string `json:"sparkConfig,omitempty" xml:"sparkConfig,omitempty"`
}

func (s CreateSparkSessionRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateSparkSessionRequest) GoString() string {
	return s.String()
}

func (s *CreateSparkSessionRequest) GetLivyConfig() map[string]*string {
	return s.LivyConfig
}

func (s *CreateSparkSessionRequest) GetLivyName() *string {
	return s.LivyName
}

func (s *CreateSparkSessionRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *CreateSparkSessionRequest) GetQuotaNickName() *string {
	return s.QuotaNickName
}

func (s *CreateSparkSessionRequest) GetSparkConfig() *string {
	return s.SparkConfig
}

func (s *CreateSparkSessionRequest) SetLivyConfig(v map[string]*string) *CreateSparkSessionRequest {
	s.LivyConfig = v
	return s
}

func (s *CreateSparkSessionRequest) SetLivyName(v string) *CreateSparkSessionRequest {
	s.LivyName = &v
	return s
}

func (s *CreateSparkSessionRequest) SetProjectName(v string) *CreateSparkSessionRequest {
	s.ProjectName = &v
	return s
}

func (s *CreateSparkSessionRequest) SetQuotaNickName(v string) *CreateSparkSessionRequest {
	s.QuotaNickName = &v
	return s
}

func (s *CreateSparkSessionRequest) SetSparkConfig(v string) *CreateSparkSessionRequest {
	s.SparkConfig = &v
	return s
}

func (s *CreateSparkSessionRequest) Validate() error {
	return dara.Validate(s)
}
