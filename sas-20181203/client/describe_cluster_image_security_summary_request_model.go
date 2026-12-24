// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeClusterImageSecuritySummaryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterId(v string) *DescribeClusterImageSecuritySummaryRequest
	GetClusterId() *string
	SetContainerFieldName(v string) *DescribeClusterImageSecuritySummaryRequest
	GetContainerFieldName() *string
	SetContainerFieldValue(v string) *DescribeClusterImageSecuritySummaryRequest
	GetContainerFieldValue() *string
	SetImageDigest(v string) *DescribeClusterImageSecuritySummaryRequest
	GetImageDigest() *string
	SetImageRepoName(v string) *DescribeClusterImageSecuritySummaryRequest
	GetImageRepoName() *string
	SetImageRepoNamespace(v string) *DescribeClusterImageSecuritySummaryRequest
	GetImageRepoNamespace() *string
	SetImageTag(v string) *DescribeClusterImageSecuritySummaryRequest
	GetImageTag() *string
	SetResourceDirectoryAccountId(v int64) *DescribeClusterImageSecuritySummaryRequest
	GetResourceDirectoryAccountId() *int64
	SetResourceOwnerId(v int64) *DescribeClusterImageSecuritySummaryRequest
	GetResourceOwnerId() *int64
	SetSourceIp(v string) *DescribeClusterImageSecuritySummaryRequest
	GetSourceIp() *string
}

type DescribeClusterImageSecuritySummaryRequest struct {
	// The cluster ID.
	//
	// example:
	//
	// c3aaf6c8085f84791882eef200cd2****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The container search field. Valid values:
	//
	// - **instanceId**: the container instance ID
	//
	// - **clusterId**: the cluster ID
	//
	// - **regionId**: the container region
	//
	// - **clusterName**: the cluster name
	//
	// - **image**: the image name
	//
	// - **imageRepoName**: the image repository name
	//
	// - **imageRepoNamespace**: the image repository namespace
	//
	// - **imageRepoTag**: the image repository tag
	//
	// - **imageDigest**: the image digest
	//
	// - **clusterType**: the cluster type
	//
	// - **hostIp**: the public IP address
	//
	// - **pod**: the pod
	//
	// - **podIp**: the pod IP address
	//
	// - **containerId**: the container ID
	//
	// - **vulStatus**: whether the container has vulnerabilities
	//
	// - **alarmStatus**: whether the container has security alerts
	//
	// - **riskStatus**: whether the container has risks
	//
	// - **riskLevel**: the container risk level
	//
	// - **containerScope**: the container type
	//
	// example:
	//
	// clusterId
	ContainerFieldName *string `json:"ContainerFieldName,omitempty" xml:"ContainerFieldName,omitempty"`
	// The value of the container search field.
	//
	// example:
	//
	// c2ac28b2d0c734df29a21d29f18ac****
	ContainerFieldValue *string `json:"ContainerFieldValue,omitempty" xml:"ContainerFieldValue,omitempty"`
	// The image digest.
	//
	// example:
	//
	// 402902de6480a020b9f29e7105e77b8a218bc1cccbc3935d3b38c8ea9ba2****
	ImageDigest *string `json:"ImageDigest,omitempty" xml:"ImageDigest,omitempty"`
	// The image repository name.
	//
	// example:
	//
	// repo
	ImageRepoName *string `json:"ImageRepoName,omitempty" xml:"ImageRepoName,omitempty"`
	// The image repository namespace.
	//
	// example:
	//
	// namespace
	ImageRepoNamespace *string `json:"ImageRepoNamespace,omitempty" xml:"ImageRepoNamespace,omitempty"`
	// The image tag.
	//
	// example:
	//
	// 3.54.0.1
	ImageTag *string `json:"ImageTag,omitempty" xml:"ImageTag,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	ResourceOwnerId            *int64 `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 60.190.XXX.XXX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
}

func (s DescribeClusterImageSecuritySummaryRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeClusterImageSecuritySummaryRequest) GoString() string {
	return s.String()
}

func (s *DescribeClusterImageSecuritySummaryRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *DescribeClusterImageSecuritySummaryRequest) GetContainerFieldName() *string {
	return s.ContainerFieldName
}

func (s *DescribeClusterImageSecuritySummaryRequest) GetContainerFieldValue() *string {
	return s.ContainerFieldValue
}

func (s *DescribeClusterImageSecuritySummaryRequest) GetImageDigest() *string {
	return s.ImageDigest
}

func (s *DescribeClusterImageSecuritySummaryRequest) GetImageRepoName() *string {
	return s.ImageRepoName
}

func (s *DescribeClusterImageSecuritySummaryRequest) GetImageRepoNamespace() *string {
	return s.ImageRepoNamespace
}

func (s *DescribeClusterImageSecuritySummaryRequest) GetImageTag() *string {
	return s.ImageTag
}

func (s *DescribeClusterImageSecuritySummaryRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeClusterImageSecuritySummaryRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *DescribeClusterImageSecuritySummaryRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeClusterImageSecuritySummaryRequest) SetClusterId(v string) *DescribeClusterImageSecuritySummaryRequest {
	s.ClusterId = &v
	return s
}

func (s *DescribeClusterImageSecuritySummaryRequest) SetContainerFieldName(v string) *DescribeClusterImageSecuritySummaryRequest {
	s.ContainerFieldName = &v
	return s
}

func (s *DescribeClusterImageSecuritySummaryRequest) SetContainerFieldValue(v string) *DescribeClusterImageSecuritySummaryRequest {
	s.ContainerFieldValue = &v
	return s
}

func (s *DescribeClusterImageSecuritySummaryRequest) SetImageDigest(v string) *DescribeClusterImageSecuritySummaryRequest {
	s.ImageDigest = &v
	return s
}

func (s *DescribeClusterImageSecuritySummaryRequest) SetImageRepoName(v string) *DescribeClusterImageSecuritySummaryRequest {
	s.ImageRepoName = &v
	return s
}

func (s *DescribeClusterImageSecuritySummaryRequest) SetImageRepoNamespace(v string) *DescribeClusterImageSecuritySummaryRequest {
	s.ImageRepoNamespace = &v
	return s
}

func (s *DescribeClusterImageSecuritySummaryRequest) SetImageTag(v string) *DescribeClusterImageSecuritySummaryRequest {
	s.ImageTag = &v
	return s
}

func (s *DescribeClusterImageSecuritySummaryRequest) SetResourceDirectoryAccountId(v int64) *DescribeClusterImageSecuritySummaryRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeClusterImageSecuritySummaryRequest) SetResourceOwnerId(v int64) *DescribeClusterImageSecuritySummaryRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *DescribeClusterImageSecuritySummaryRequest) SetSourceIp(v string) *DescribeClusterImageSecuritySummaryRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeClusterImageSecuritySummaryRequest) Validate() error {
	return dara.Validate(s)
}
