// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTagsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *UpdateTagsRequest
	GetLang() *string
	SetRegionId(v string) *UpdateTagsRequest
	GetRegionId() *string
	SetRemark(v string) *UpdateTagsRequest
	GetRemark() *string
	SetRoleFor(v int64) *UpdateTagsRequest
	GetRoleFor() *int64
	SetRoleType(v int32) *UpdateTagsRequest
	GetRoleType() *int32
	SetTags(v []*string) *UpdateTagsRequest
	GetTags() []*string
	SetTargetRelation(v string) *UpdateTagsRequest
	GetTargetRelation() *string
	SetTargetType(v string) *UpdateTagsRequest
	GetTargetType() *string
	SetTargetUuid(v string) *UpdateTagsRequest
	GetTargetUuid() *string
}

type UpdateTagsRequest struct {
	// The language of the returned message. Set the value to zh for Chinese or en for English. Explicitly specify this parameter.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The region where the data management center of Cloud Threat Detection and Response (CTDR) is located. Use cn-hangzhou for the Chinese mainland and ap-southeast-1 for regions outside China.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The remark for this tag update.
	//
	// example:
	//
	// Alert review completed
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The UID of the member accounts specified when the administrator switches to the member accounts perspective.
	//
	// example:
	//
	// 113091674488****
	RoleFor *int64 `json:"RoleFor,omitempty" xml:"RoleFor,omitempty"`
	// The operation perspective. A value of 0 indicates the current account, and a value of 1 indicates all accounts in the enterprise.
	//
	// example:
	//
	// 0
	RoleType *int32 `json:"RoleType,omitempty" xml:"RoleType,omitempty"`
	// The list of custom tags to be retained after the update. The service removes leading and trailing spaces, empty tags, and duplicates. Passing an empty list clears the custom tags of the target.
	Tags []*string `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// The association information of the target. When updating entity tags, pass a JSON object string containing incident_uuid to specify the incident to which the entity belongs. If the associated incident is missing, the entity tags are not updated.
	//
	// example:
	//
	// {"incident_uuid":"85ea4241-798f-4684-a876-65d4f0c3****"}
	TargetRelation *string `json:"TargetRelation,omitempty" xml:"TargetRelation,omitempty"`
	// The object type associated with the label. alert indicates alerting, incident indicates an event, and entity indicates an entity.
	//
	// example:
	//
	// entity
	TargetType *string `json:"TargetType,omitempty" xml:"TargetType,omitempty"`
	// The UUID of the object whose tags are to be updated. Specify the UUID of the alert, incident, or entity based on TargetType.
	//
	// example:
	//
	// a2d7c854df624c2aa5ec7f34a1b3****
	TargetUuid *string `json:"TargetUuid,omitempty" xml:"TargetUuid,omitempty"`
}

func (s UpdateTagsRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateTagsRequest) GoString() string {
	return s.String()
}

func (s *UpdateTagsRequest) GetLang() *string {
	return s.Lang
}

func (s *UpdateTagsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *UpdateTagsRequest) GetRemark() *string {
	return s.Remark
}

func (s *UpdateTagsRequest) GetRoleFor() *int64 {
	return s.RoleFor
}

func (s *UpdateTagsRequest) GetRoleType() *int32 {
	return s.RoleType
}

func (s *UpdateTagsRequest) GetTags() []*string {
	return s.Tags
}

func (s *UpdateTagsRequest) GetTargetRelation() *string {
	return s.TargetRelation
}

func (s *UpdateTagsRequest) GetTargetType() *string {
	return s.TargetType
}

func (s *UpdateTagsRequest) GetTargetUuid() *string {
	return s.TargetUuid
}

func (s *UpdateTagsRequest) SetLang(v string) *UpdateTagsRequest {
	s.Lang = &v
	return s
}

func (s *UpdateTagsRequest) SetRegionId(v string) *UpdateTagsRequest {
	s.RegionId = &v
	return s
}

func (s *UpdateTagsRequest) SetRemark(v string) *UpdateTagsRequest {
	s.Remark = &v
	return s
}

func (s *UpdateTagsRequest) SetRoleFor(v int64) *UpdateTagsRequest {
	s.RoleFor = &v
	return s
}

func (s *UpdateTagsRequest) SetRoleType(v int32) *UpdateTagsRequest {
	s.RoleType = &v
	return s
}

func (s *UpdateTagsRequest) SetTags(v []*string) *UpdateTagsRequest {
	s.Tags = v
	return s
}

func (s *UpdateTagsRequest) SetTargetRelation(v string) *UpdateTagsRequest {
	s.TargetRelation = &v
	return s
}

func (s *UpdateTagsRequest) SetTargetType(v string) *UpdateTagsRequest {
	s.TargetType = &v
	return s
}

func (s *UpdateTagsRequest) SetTargetUuid(v string) *UpdateTagsRequest {
	s.TargetUuid = &v
	return s
}

func (s *UpdateTagsRequest) Validate() error {
	return dara.Validate(s)
}
