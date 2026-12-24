// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlertTargetConflictOrigin interface {
	dara.Model
	String() string
	GoString() string
	SetGmtModified(v string) *AlertTargetConflictOrigin
	GetGmtModified() *string
	SetIdentifier(v string) *AlertTargetConflictOrigin
	GetIdentifier() *string
	SetName(v string) *AlertTargetConflictOrigin
	GetName() *string
	SetOriginKind(v string) *AlertTargetConflictOrigin
	GetOriginKind() *string
}

type AlertTargetConflictOrigin struct {
	// ISO 8601 格式，包含时区；不是同步完成时间，可为空。
	GmtModified *string `json:"gmtModified,omitempty" xml:"gmtModified,omitempty"`
	// 新检测原样保存并返回原点业务标识，不脱敏，不返回物理行 ID。
	Identifier *string `json:"identifier,omitempty" xml:"identifier,omitempty"`
	// 新检测原样保存并返回原点名称，不脱敏；按纯文本展示。
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// 独立对象或派生对象的原点类型，例如 DIRECT_WEBHOOK、CONTACT_CALLBACK。
	OriginKind *string `json:"originKind,omitempty" xml:"originKind,omitempty"`
}

func (s AlertTargetConflictOrigin) String() string {
	return dara.Prettify(s)
}

func (s AlertTargetConflictOrigin) GoString() string {
	return s.String()
}

func (s *AlertTargetConflictOrigin) GetGmtModified() *string {
	return s.GmtModified
}

func (s *AlertTargetConflictOrigin) GetIdentifier() *string {
	return s.Identifier
}

func (s *AlertTargetConflictOrigin) GetName() *string {
	return s.Name
}

func (s *AlertTargetConflictOrigin) GetOriginKind() *string {
	return s.OriginKind
}

func (s *AlertTargetConflictOrigin) SetGmtModified(v string) *AlertTargetConflictOrigin {
	s.GmtModified = &v
	return s
}

func (s *AlertTargetConflictOrigin) SetIdentifier(v string) *AlertTargetConflictOrigin {
	s.Identifier = &v
	return s
}

func (s *AlertTargetConflictOrigin) SetName(v string) *AlertTargetConflictOrigin {
	s.Name = &v
	return s
}

func (s *AlertTargetConflictOrigin) SetOriginKind(v string) *AlertTargetConflictOrigin {
	s.OriginKind = &v
	return s
}

func (s *AlertTargetConflictOrigin) Validate() error {
	return dara.Validate(s)
}
