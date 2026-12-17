// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPluginSupportKernelStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetList(v []*ListPluginSupportKernelStatusResponseBodyList) *ListPluginSupportKernelStatusResponseBody
	GetList() []*ListPluginSupportKernelStatusResponseBodyList
	SetRequestId(v string) *ListPluginSupportKernelStatusResponseBody
	GetRequestId() *string
}

type ListPluginSupportKernelStatusResponseBody struct {
	// The list of information about the kernels supported by the plugin.
	List []*ListPluginSupportKernelStatusResponseBodyList `json:"List,omitempty" xml:"List,omitempty" type:"Repeated"`
	// Id of the request
	//
	// example:
	//
	// F8B6F758-BCD4-597A-8A2C-DA5A552C****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListPluginSupportKernelStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListPluginSupportKernelStatusResponseBody) GoString() string {
	return s.String()
}

func (s *ListPluginSupportKernelStatusResponseBody) GetList() []*ListPluginSupportKernelStatusResponseBodyList {
	return s.List
}

func (s *ListPluginSupportKernelStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListPluginSupportKernelStatusResponseBody) SetList(v []*ListPluginSupportKernelStatusResponseBodyList) *ListPluginSupportKernelStatusResponseBody {
	s.List = v
	return s
}

func (s *ListPluginSupportKernelStatusResponseBody) SetRequestId(v string) *ListPluginSupportKernelStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListPluginSupportKernelStatusResponseBody) Validate() error {
	if s.List != nil {
		for _, item := range s.List {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListPluginSupportKernelStatusResponseBodyList struct {
	// The name of the plugin type. Valid values:
	//
	// - **alihips**: Executes the virus and trojan protection feature.
	//
	// - **alisecguard**: Executes the attack prevention feature.
	//
	// - **alinet**: Protects servers against network-side attacks.
	//
	// - **aliwebguard**: Executes the file tamper-proofing feature.
	//
	// example:
	//
	// alihips
	PluginName *string `json:"PluginName,omitempty" xml:"PluginName,omitempty"`
	// Indicates whether the plugin is supported. Valid values:
	//
	// - **true**: Supported.
	//
	// - **false**: Not supported.
	//
	// example:
	//
	// true
	Support *bool `json:"Support,omitempty" xml:"Support,omitempty"`
}

func (s ListPluginSupportKernelStatusResponseBodyList) String() string {
	return dara.Prettify(s)
}

func (s ListPluginSupportKernelStatusResponseBodyList) GoString() string {
	return s.String()
}

func (s *ListPluginSupportKernelStatusResponseBodyList) GetPluginName() *string {
	return s.PluginName
}

func (s *ListPluginSupportKernelStatusResponseBodyList) GetSupport() *bool {
	return s.Support
}

func (s *ListPluginSupportKernelStatusResponseBodyList) SetPluginName(v string) *ListPluginSupportKernelStatusResponseBodyList {
	s.PluginName = &v
	return s
}

func (s *ListPluginSupportKernelStatusResponseBodyList) SetSupport(v bool) *ListPluginSupportKernelStatusResponseBodyList {
	s.Support = &v
	return s
}

func (s *ListPluginSupportKernelStatusResponseBodyList) Validate() error {
	return dara.Validate(s)
}
