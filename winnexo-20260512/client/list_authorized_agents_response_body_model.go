// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAuthorizedAgentsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAgentNames(v []*string) *ListAuthorizedAgentsResponseBody
	GetAgentNames() []*string
	SetCode(v string) *ListAuthorizedAgentsResponseBody
	GetCode() *string
	SetItems(v []*ListAuthorizedAgentsResponseBodyItems) *ListAuthorizedAgentsResponseBody
	GetItems() []*ListAuthorizedAgentsResponseBodyItems
	SetMessage(v string) *ListAuthorizedAgentsResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListAuthorizedAgentsResponseBody
	GetRequestId() *string
}

type ListAuthorizedAgentsResponseBody struct {
	// The agent names.
	//
	// example:
	//
	// ["weather"]
	AgentNames []*string `json:"agentNames,omitempty" xml:"agentNames,omitempty" type:"Repeated"`
	// The status code.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// 与 agentNames 同序的授权数字员工展示信息
	Items []*ListAuthorizedAgentsResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The status code description.
	//
	// example:
	//
	// ok
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 019FF406-1B10-0065-A97D-2D1920C2A03D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListAuthorizedAgentsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListAuthorizedAgentsResponseBody) GoString() string {
	return s.String()
}

func (s *ListAuthorizedAgentsResponseBody) GetAgentNames() []*string {
	return s.AgentNames
}

func (s *ListAuthorizedAgentsResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListAuthorizedAgentsResponseBody) GetItems() []*ListAuthorizedAgentsResponseBodyItems {
	return s.Items
}

func (s *ListAuthorizedAgentsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListAuthorizedAgentsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListAuthorizedAgentsResponseBody) SetAgentNames(v []*string) *ListAuthorizedAgentsResponseBody {
	s.AgentNames = v
	return s
}

func (s *ListAuthorizedAgentsResponseBody) SetCode(v string) *ListAuthorizedAgentsResponseBody {
	s.Code = &v
	return s
}

func (s *ListAuthorizedAgentsResponseBody) SetItems(v []*ListAuthorizedAgentsResponseBodyItems) *ListAuthorizedAgentsResponseBody {
	s.Items = v
	return s
}

func (s *ListAuthorizedAgentsResponseBody) SetMessage(v string) *ListAuthorizedAgentsResponseBody {
	s.Message = &v
	return s
}

func (s *ListAuthorizedAgentsResponseBody) SetRequestId(v string) *ListAuthorizedAgentsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListAuthorizedAgentsResponseBody) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListAuthorizedAgentsResponseBodyItems struct {
	// 头像地址，未配置或有歧义时返回空字符串
	//
	// example:
	//
	// https://example.com/avatar.png
	AvatarUrl *string `json:"avatarUrl,omitempty" xml:"avatarUrl,omitempty"`
	// 展示名，缺失或有歧义时返回技术名
	//
	// example:
	//
	// 销售助手
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// 数字员工技术名
	//
	// example:
	//
	// sales
	OperatingObjectName *string `json:"operatingObjectName,omitempty" xml:"operatingObjectName,omitempty"`
}

func (s ListAuthorizedAgentsResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s ListAuthorizedAgentsResponseBodyItems) GoString() string {
	return s.String()
}

func (s *ListAuthorizedAgentsResponseBodyItems) GetAvatarUrl() *string {
	return s.AvatarUrl
}

func (s *ListAuthorizedAgentsResponseBodyItems) GetDisplayName() *string {
	return s.DisplayName
}

func (s *ListAuthorizedAgentsResponseBodyItems) GetOperatingObjectName() *string {
	return s.OperatingObjectName
}

func (s *ListAuthorizedAgentsResponseBodyItems) SetAvatarUrl(v string) *ListAuthorizedAgentsResponseBodyItems {
	s.AvatarUrl = &v
	return s
}

func (s *ListAuthorizedAgentsResponseBodyItems) SetDisplayName(v string) *ListAuthorizedAgentsResponseBodyItems {
	s.DisplayName = &v
	return s
}

func (s *ListAuthorizedAgentsResponseBodyItems) SetOperatingObjectName(v string) *ListAuthorizedAgentsResponseBodyItems {
	s.OperatingObjectName = &v
	return s
}

func (s *ListAuthorizedAgentsResponseBodyItems) Validate() error {
	return dara.Validate(s)
}
