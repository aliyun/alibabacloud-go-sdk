// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateInterceptionTargetRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppName(v string) *CreateInterceptionTargetRequest
	GetAppName() *string
	SetClusterId(v string) *CreateInterceptionTargetRequest
	GetClusterId() *string
	SetClusterName(v string) *CreateInterceptionTargetRequest
	GetClusterName() *string
	SetImageList(v []*string) *CreateInterceptionTargetRequest
	GetImageList() []*string
	SetNamespace(v string) *CreateInterceptionTargetRequest
	GetNamespace() *string
	SetResourceDirectoryAccountId(v int64) *CreateInterceptionTargetRequest
	GetResourceDirectoryAccountId() *int64
	SetTagList(v []*string) *CreateInterceptionTargetRequest
	GetTagList() []*string
	SetTargetName(v string) *CreateInterceptionTargetRequest
	GetTargetName() *string
	SetTargetType(v string) *CreateInterceptionTargetRequest
	GetTargetType() *string
}

type CreateInterceptionTargetRequest struct {
	// Specifies the application name included in the network object.
	//
	// example:
	//
	// frontend
	AppName *string `json:"AppName,omitempty" xml:"AppName,omitempty"`
	// The cluster ID.
	//
	// example:
	//
	// cc20a1024011c44b6a8710d6f8b****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The cluster name.
	//
	// example:
	//
	// sas-test-cnnf
	ClusterName *string `json:"ClusterName,omitempty" xml:"ClusterName,omitempty"`
	// Specifies the list of images included in the network object.
	ImageList []*string `json:"ImageList,omitempty" xml:"ImageList,omitempty" type:"Repeated"`
	// Specifies the namespace included in the network object.
	//
	// This parameter is required.
	//
	// example:
	//
	// default
	Namespace *string `json:"Namespace,omitempty" xml:"Namespace,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// Specifies the list of tags included in the network object.
	TagList []*string `json:"TagList,omitempty" xml:"TagList,omitempty" type:"Repeated"`
	// The name of the interception target.
	//
	// This parameter is required.
	//
	// example:
	//
	// test
	TargetName *string `json:"TargetName,omitempty" xml:"TargetName,omitempty"`
	// The object type. Valid values:
	//
	// - **IMAGE**: image
	//
	// This parameter is required.
	//
	// example:
	//
	// IMAGE
	TargetType *string `json:"TargetType,omitempty" xml:"TargetType,omitempty"`
}

func (s CreateInterceptionTargetRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateInterceptionTargetRequest) GoString() string {
	return s.String()
}

func (s *CreateInterceptionTargetRequest) GetAppName() *string {
	return s.AppName
}

func (s *CreateInterceptionTargetRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *CreateInterceptionTargetRequest) GetClusterName() *string {
	return s.ClusterName
}

func (s *CreateInterceptionTargetRequest) GetImageList() []*string {
	return s.ImageList
}

func (s *CreateInterceptionTargetRequest) GetNamespace() *string {
	return s.Namespace
}

func (s *CreateInterceptionTargetRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CreateInterceptionTargetRequest) GetTagList() []*string {
	return s.TagList
}

func (s *CreateInterceptionTargetRequest) GetTargetName() *string {
	return s.TargetName
}

func (s *CreateInterceptionTargetRequest) GetTargetType() *string {
	return s.TargetType
}

func (s *CreateInterceptionTargetRequest) SetAppName(v string) *CreateInterceptionTargetRequest {
	s.AppName = &v
	return s
}

func (s *CreateInterceptionTargetRequest) SetClusterId(v string) *CreateInterceptionTargetRequest {
	s.ClusterId = &v
	return s
}

func (s *CreateInterceptionTargetRequest) SetClusterName(v string) *CreateInterceptionTargetRequest {
	s.ClusterName = &v
	return s
}

func (s *CreateInterceptionTargetRequest) SetImageList(v []*string) *CreateInterceptionTargetRequest {
	s.ImageList = v
	return s
}

func (s *CreateInterceptionTargetRequest) SetNamespace(v string) *CreateInterceptionTargetRequest {
	s.Namespace = &v
	return s
}

func (s *CreateInterceptionTargetRequest) SetResourceDirectoryAccountId(v int64) *CreateInterceptionTargetRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CreateInterceptionTargetRequest) SetTagList(v []*string) *CreateInterceptionTargetRequest {
	s.TagList = v
	return s
}

func (s *CreateInterceptionTargetRequest) SetTargetName(v string) *CreateInterceptionTargetRequest {
	s.TargetName = &v
	return s
}

func (s *CreateInterceptionTargetRequest) SetTargetType(v string) *CreateInterceptionTargetRequest {
	s.TargetType = &v
	return s
}

func (s *CreateInterceptionTargetRequest) Validate() error {
	return dara.Validate(s)
}
