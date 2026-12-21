// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGuardAccessResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v []*ListGuardAccessResponseBodyData) *ListGuardAccessResponseBody
	GetData() []*ListGuardAccessResponseBodyData
	SetRequestId(v string) *ListGuardAccessResponseBody
	GetRequestId() *string
}

type ListGuardAccessResponseBody struct {
	// The returned data.
	//
	// example:
	//
	// []
	Data []*ListGuardAccessResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The ID assigned by the backend to uniquely identify a request. You can use this ID to troubleshoot issues.
	//
	// example:
	//
	// 01A29771-4439-539C-9958-D03852222EB0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListGuardAccessResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListGuardAccessResponseBody) GoString() string {
	return s.String()
}

func (s *ListGuardAccessResponseBody) GetData() []*ListGuardAccessResponseBodyData {
	return s.Data
}

func (s *ListGuardAccessResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListGuardAccessResponseBody) SetData(v []*ListGuardAccessResponseBodyData) *ListGuardAccessResponseBody {
	s.Data = v
	return s
}

func (s *ListGuardAccessResponseBody) SetRequestId(v string) *ListGuardAccessResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListGuardAccessResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListGuardAccessResponseBodyData struct {
	// The channel.
	//
	// example:
	//
	// bailian
	Channel *string `json:"Channel,omitempty" xml:"Channel,omitempty"`
	// The detailed provisioning configuration.
	//
	// example:
	//
	// {}
	Config map[string]interface{} `json:"Config,omitempty" xml:"Config,omitempty"`
	// The creation time.
	//
	// example:
	//
	// 2026-12-21 10:35:45
	GmtCreate *string `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The time when the configuration was last modified.
	//
	// example:
	//
	// 2026-12-21 10:35:45
	GmtModified *string `json:"GmtModified,omitempty" xml:"GmtModified,omitempty"`
	// Indicates whether the configuration is the default value.
	//
	// example:
	//
	// false
	IsDefault *bool `json:"IsDefault,omitempty" xml:"IsDefault,omitempty"`
	// The name.
	//
	// example:
	//
	// Model Studio default protection
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the provisioning configuration.
	//
	// example:
	//
	// bailian_9dqbxzvbvv5g7xhg
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The version number.
	//
	// example:
	//
	// 1785898163
	Version *int32 `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s ListGuardAccessResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListGuardAccessResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListGuardAccessResponseBodyData) GetChannel() *string {
	return s.Channel
}

func (s *ListGuardAccessResponseBodyData) GetConfig() map[string]interface{} {
	return s.Config
}

func (s *ListGuardAccessResponseBodyData) GetGmtCreate() *string {
	return s.GmtCreate
}

func (s *ListGuardAccessResponseBodyData) GetGmtModified() *string {
	return s.GmtModified
}

func (s *ListGuardAccessResponseBodyData) GetIsDefault() *bool {
	return s.IsDefault
}

func (s *ListGuardAccessResponseBodyData) GetName() *string {
	return s.Name
}

func (s *ListGuardAccessResponseBodyData) GetTemplateId() *string {
	return s.TemplateId
}

func (s *ListGuardAccessResponseBodyData) GetVersion() *int32 {
	return s.Version
}

func (s *ListGuardAccessResponseBodyData) SetChannel(v string) *ListGuardAccessResponseBodyData {
	s.Channel = &v
	return s
}

func (s *ListGuardAccessResponseBodyData) SetConfig(v map[string]interface{}) *ListGuardAccessResponseBodyData {
	s.Config = v
	return s
}

func (s *ListGuardAccessResponseBodyData) SetGmtCreate(v string) *ListGuardAccessResponseBodyData {
	s.GmtCreate = &v
	return s
}

func (s *ListGuardAccessResponseBodyData) SetGmtModified(v string) *ListGuardAccessResponseBodyData {
	s.GmtModified = &v
	return s
}

func (s *ListGuardAccessResponseBodyData) SetIsDefault(v bool) *ListGuardAccessResponseBodyData {
	s.IsDefault = &v
	return s
}

func (s *ListGuardAccessResponseBodyData) SetName(v string) *ListGuardAccessResponseBodyData {
	s.Name = &v
	return s
}

func (s *ListGuardAccessResponseBodyData) SetTemplateId(v string) *ListGuardAccessResponseBodyData {
	s.TemplateId = &v
	return s
}

func (s *ListGuardAccessResponseBodyData) SetVersion(v int32) *ListGuardAccessResponseBodyData {
	s.Version = &v
	return s
}

func (s *ListGuardAccessResponseBodyData) Validate() error {
	return dara.Validate(s)
}
