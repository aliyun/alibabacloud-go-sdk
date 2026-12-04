// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifySandboxTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDefaultCpu(v string) *ModifySandboxTemplateRequest
	GetDefaultCpu() *string
	SetDefaultDisk(v string) *ModifySandboxTemplateRequest
	GetDefaultDisk() *string
	SetDefaultMemory(v string) *ModifySandboxTemplateRequest
	GetDefaultMemory() *string
	SetImage(v string) *ModifySandboxTemplateRequest
	GetImage() *string
	SetInstanceName(v string) *ModifySandboxTemplateRequest
	GetInstanceName() *string
	SetRegionId(v string) *ModifySandboxTemplateRequest
	GetRegionId() *string
	SetReplicas(v int64) *ModifySandboxTemplateRequest
	GetReplicas() *int64
	SetTags(v map[string]*string) *ModifySandboxTemplateRequest
	GetTags() map[string]*string
	SetTemplateId(v string) *ModifySandboxTemplateRequest
	GetTemplateId() *string
}

type ModifySandboxTemplateRequest struct {
	// The number of CPUs for sandboxes created by using this template. Valid values: 1 to 4.
	//
	// example:
	//
	// 1
	DefaultCpu *string `json:"DefaultCpu,omitempty" xml:"DefaultCpu,omitempty"`
	// The default disk space for sandboxes created by using this template.
	//
	// example:
	//
	// 30Gi
	DefaultDisk *string `json:"DefaultDisk,omitempty" xml:"DefaultDisk,omitempty"`
	// The memory size for sandboxes created by using this template. Unit: GiB. Valid values: 1 to 8.
	//
	// example:
	//
	// 1Gi
	DefaultMemory *string `json:"DefaultMemory,omitempty" xml:"DefaultMemory,omitempty"`
	// The container image used by the sandbox template. Format: `[registry/]<repo>[:tag][@sha256:digest]`.
	//
	// example:
	//
	// registry.example.com/example/sandbox:1.0
	Image *string `json:"Image,omitempty" xml:"Image,omitempty"`
	// The ID of the AI application instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// ra-supabase-8moov5lxba****
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The initial number of instances. Valid values: 1 to 1000.
	//
	// example:
	//
	// 2
	Replicas *int64 `json:"Replicas,omitempty" xml:"Replicas,omitempty"`
	// The custom tags of the sandbox template. The key is the tag name, and the value is the tag value. You cannot use the system-reserved tags createdBy and hidden.
	Tags map[string]*string `json:"Tags,omitempty" xml:"Tags,omitempty"`
	// The ID of the sandbox template.
	//
	// This parameter is required.
	//
	// example:
	//
	// desktop-xxx
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
}

func (s ModifySandboxTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifySandboxTemplateRequest) GoString() string {
	return s.String()
}

func (s *ModifySandboxTemplateRequest) GetDefaultCpu() *string {
	return s.DefaultCpu
}

func (s *ModifySandboxTemplateRequest) GetDefaultDisk() *string {
	return s.DefaultDisk
}

func (s *ModifySandboxTemplateRequest) GetDefaultMemory() *string {
	return s.DefaultMemory
}

func (s *ModifySandboxTemplateRequest) GetImage() *string {
	return s.Image
}

func (s *ModifySandboxTemplateRequest) GetInstanceName() *string {
	return s.InstanceName
}

func (s *ModifySandboxTemplateRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifySandboxTemplateRequest) GetReplicas() *int64 {
	return s.Replicas
}

func (s *ModifySandboxTemplateRequest) GetTags() map[string]*string {
	return s.Tags
}

func (s *ModifySandboxTemplateRequest) GetTemplateId() *string {
	return s.TemplateId
}

func (s *ModifySandboxTemplateRequest) SetDefaultCpu(v string) *ModifySandboxTemplateRequest {
	s.DefaultCpu = &v
	return s
}

func (s *ModifySandboxTemplateRequest) SetDefaultDisk(v string) *ModifySandboxTemplateRequest {
	s.DefaultDisk = &v
	return s
}

func (s *ModifySandboxTemplateRequest) SetDefaultMemory(v string) *ModifySandboxTemplateRequest {
	s.DefaultMemory = &v
	return s
}

func (s *ModifySandboxTemplateRequest) SetImage(v string) *ModifySandboxTemplateRequest {
	s.Image = &v
	return s
}

func (s *ModifySandboxTemplateRequest) SetInstanceName(v string) *ModifySandboxTemplateRequest {
	s.InstanceName = &v
	return s
}

func (s *ModifySandboxTemplateRequest) SetRegionId(v string) *ModifySandboxTemplateRequest {
	s.RegionId = &v
	return s
}

func (s *ModifySandboxTemplateRequest) SetReplicas(v int64) *ModifySandboxTemplateRequest {
	s.Replicas = &v
	return s
}

func (s *ModifySandboxTemplateRequest) SetTags(v map[string]*string) *ModifySandboxTemplateRequest {
	s.Tags = v
	return s
}

func (s *ModifySandboxTemplateRequest) SetTemplateId(v string) *ModifySandboxTemplateRequest {
	s.TemplateId = &v
	return s
}

func (s *ModifySandboxTemplateRequest) Validate() error {
	return dara.Validate(s)
}
