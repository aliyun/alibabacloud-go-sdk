// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateJenkinsImageRegistryNameRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegistryId(v int64) *UpdateJenkinsImageRegistryNameRequest
	GetRegistryId() *int64
	SetRegistryName(v string) *UpdateJenkinsImageRegistryNameRequest
	GetRegistryName() *string
	SetResourceDirectoryAccountId(v int64) *UpdateJenkinsImageRegistryNameRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *UpdateJenkinsImageRegistryNameRequest
	GetSourceIp() *string
}

type UpdateJenkinsImageRegistryNameRequest struct {
	// The ID of the image repository. You can call the [PageImageRegistry](~~PageImageRegistry~~) operation to obtain this parameter.
	//
	// example:
	//
	// 25090
	RegistryId *int64 `json:"RegistryId,omitempty" xml:"RegistryId,omitempty"`
	// The name of the image repository.
	//
	// example:
	//
	// a0603tk1
	RegistryName *string `json:"RegistryName,omitempty" xml:"RegistryName,omitempty"`
	// The ID of the member accounts in the resource folder, which is an Alibaba Cloud account. You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 121.33.XXX.XXX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s UpdateJenkinsImageRegistryNameRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateJenkinsImageRegistryNameRequest) GoString() string {
	return s.String()
}

func (s *UpdateJenkinsImageRegistryNameRequest) GetRegistryId() *int64 {
	return s.RegistryId
}

func (s *UpdateJenkinsImageRegistryNameRequest) GetRegistryName() *string {
	return s.RegistryName
}

func (s *UpdateJenkinsImageRegistryNameRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *UpdateJenkinsImageRegistryNameRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *UpdateJenkinsImageRegistryNameRequest) SetRegistryId(v int64) *UpdateJenkinsImageRegistryNameRequest {
	s.RegistryId = &v
	return s
}

func (s *UpdateJenkinsImageRegistryNameRequest) SetRegistryName(v string) *UpdateJenkinsImageRegistryNameRequest {
	s.RegistryName = &v
	return s
}

func (s *UpdateJenkinsImageRegistryNameRequest) SetResourceDirectoryAccountId(v int64) *UpdateJenkinsImageRegistryNameRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *UpdateJenkinsImageRegistryNameRequest) SetSourceIp(v string) *UpdateJenkinsImageRegistryNameRequest {
	s.SourceIp = &v
	return s
}

func (s *UpdateJenkinsImageRegistryNameRequest) Validate() error {
	return dara.Validate(s)
}
