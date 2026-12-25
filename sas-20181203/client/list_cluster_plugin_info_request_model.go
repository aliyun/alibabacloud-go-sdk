// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListClusterPluginInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClusterIds(v []*string) *ListClusterPluginInfoRequest
	GetClusterIds() []*string
	SetLang(v string) *ListClusterPluginInfoRequest
	GetLang() *string
	SetPluginName(v string) *ListClusterPluginInfoRequest
	GetPluginName() *string
	SetResourceDirectoryAccountId(v int64) *ListClusterPluginInfoRequest
	GetResourceDirectoryAccountId() *int64
}

type ListClusterPluginInfoRequest struct {
	// The list of cluster IDs.
	//
	// This parameter is required.
	ClusterIds []*string `json:"ClusterIds,omitempty" xml:"ClusterIds,omitempty" type:"Repeated"`
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The name of the plugin.
	//
	// example:
	//
	// alihips
	PluginName *string `json:"PluginName,omitempty" xml:"PluginName,omitempty"`
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListClusterPluginInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s ListClusterPluginInfoRequest) GoString() string {
	return s.String()
}

func (s *ListClusterPluginInfoRequest) GetClusterIds() []*string {
	return s.ClusterIds
}

func (s *ListClusterPluginInfoRequest) GetLang() *string {
	return s.Lang
}

func (s *ListClusterPluginInfoRequest) GetPluginName() *string {
	return s.PluginName
}

func (s *ListClusterPluginInfoRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListClusterPluginInfoRequest) SetClusterIds(v []*string) *ListClusterPluginInfoRequest {
	s.ClusterIds = v
	return s
}

func (s *ListClusterPluginInfoRequest) SetLang(v string) *ListClusterPluginInfoRequest {
	s.Lang = &v
	return s
}

func (s *ListClusterPluginInfoRequest) SetPluginName(v string) *ListClusterPluginInfoRequest {
	s.PluginName = &v
	return s
}

func (s *ListClusterPluginInfoRequest) SetResourceDirectoryAccountId(v int64) *ListClusterPluginInfoRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListClusterPluginInfoRequest) Validate() error {
	return dara.Validate(s)
}
