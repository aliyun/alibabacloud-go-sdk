// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iKillJobsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v string) *KillJobsRequest
	GetBody() *string
	SetRegion(v string) *KillJobsRequest
	GetRegion() *string
	SetTenantId(v string) *KillJobsRequest
	GetTenantId() *string
}

type KillJobsRequest struct {
	// The JSON array where each item contains an instanceId and a projectName. The instanceId is the instance ID returned by ListJobInfos, and the projectName is the name of the project to which the instance belongs.
	//
	// example:
	//
	// [
	//
	//   {
	//
	//     "instanceId": "20250108103000456ab1c2d3e4f",
	//
	//     "projectName": "example_project"
	//
	//   }
	//
	// ]
	Body *string `json:"body,omitempty" xml:"body,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The tenant ID.
	//
	// example:
	//
	// 478403690625249
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s KillJobsRequest) String() string {
	return dara.Prettify(s)
}

func (s KillJobsRequest) GoString() string {
	return s.String()
}

func (s *KillJobsRequest) GetBody() *string {
	return s.Body
}

func (s *KillJobsRequest) GetRegion() *string {
	return s.Region
}

func (s *KillJobsRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *KillJobsRequest) SetBody(v string) *KillJobsRequest {
	s.Body = &v
	return s
}

func (s *KillJobsRequest) SetRegion(v string) *KillJobsRequest {
	s.Region = &v
	return s
}

func (s *KillJobsRequest) SetTenantId(v string) *KillJobsRequest {
	s.TenantId = &v
	return s
}

func (s *KillJobsRequest) Validate() error {
	return dara.Validate(s)
}
