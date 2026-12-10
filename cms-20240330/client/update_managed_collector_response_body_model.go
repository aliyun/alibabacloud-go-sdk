// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateManagedCollectorResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCollectorId(v string) *UpdateManagedCollectorResponseBody
	GetCollectorId() *string
	SetRequestId(v string) *UpdateManagedCollectorResponseBody
	GetRequestId() *string
	SetRevision(v int64) *UpdateManagedCollectorResponseBody
	GetRevision() *int64
	SetStatus(v string) *UpdateManagedCollectorResponseBody
	GetStatus() *string
	SetValidation(v *UpdateManagedCollectorResponseBodyValidation) *UpdateManagedCollectorResponseBody
	GetValidation() *UpdateManagedCollectorResponseBodyValidation
}

type UpdateManagedCollectorResponseBody struct {
	// 托管 Collector 实例标识。创建接口返回该值；查询、修改和删除时使用同一实例标识。
	//
	// example:
	//
	// mc-0123456789abcdef0123456789abcdef
	CollectorId *string `json:"collectorId,omitempty" xml:"collectorId,omitempty"`
	// 本次请求的唯一标识，用于定位服务端请求和排查问题。
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// 实例修订号，表示管控已受理的实例变更修订。修改时将查询得到的当前值传入 expectedVersion。
	//
	// example:
	//
	// 1
	Revision *int64 `json:"revision,omitempty" xml:"revision,omitempty"`
	// 实例状态：Creating（创建中）、Running（运行中）、Updating（更新中）、Failed（失败）、Deleting（删除中）、Deleted（已删除）。操作受理后的状态不代表异步部署或清理已经完成。
	//
	// example:
	//
	// Updating
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 管控预检结果；仅 dryRun 请求返回，不启动 Collector。
	Validation *UpdateManagedCollectorResponseBodyValidation `json:"validation,omitempty" xml:"validation,omitempty" type:"Struct"`
}

func (s UpdateManagedCollectorResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateManagedCollectorResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateManagedCollectorResponseBody) GetCollectorId() *string {
	return s.CollectorId
}

func (s *UpdateManagedCollectorResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateManagedCollectorResponseBody) GetRevision() *int64 {
	return s.Revision
}

func (s *UpdateManagedCollectorResponseBody) GetStatus() *string {
	return s.Status
}

func (s *UpdateManagedCollectorResponseBody) GetValidation() *UpdateManagedCollectorResponseBodyValidation {
	return s.Validation
}

func (s *UpdateManagedCollectorResponseBody) SetCollectorId(v string) *UpdateManagedCollectorResponseBody {
	s.CollectorId = &v
	return s
}

func (s *UpdateManagedCollectorResponseBody) SetRequestId(v string) *UpdateManagedCollectorResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateManagedCollectorResponseBody) SetRevision(v int64) *UpdateManagedCollectorResponseBody {
	s.Revision = &v
	return s
}

func (s *UpdateManagedCollectorResponseBody) SetStatus(v string) *UpdateManagedCollectorResponseBody {
	s.Status = &v
	return s
}

func (s *UpdateManagedCollectorResponseBody) SetValidation(v *UpdateManagedCollectorResponseBodyValidation) *UpdateManagedCollectorResponseBody {
	s.Validation = v
	return s
}

func (s *UpdateManagedCollectorResponseBody) Validate() error {
	if s.Validation != nil {
		if err := s.Validation.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateManagedCollectorResponseBodyValidation struct {
	// 本次变更是否涉及私网接收协议的监听调整。true 表示需要调整，false 表示不需要。
	//
	// example:
	//
	// false
	ListenersChange *bool `json:"listenersChange,omitempty" xml:"listenersChange,omitempty"`
	// 本次变更是否涉及工作负载替换。true 表示需要替换，false 表示不需要。
	//
	// example:
	//
	// true
	PodReplacement *bool `json:"podReplacement,omitempty" xml:"podReplacement,omitempty"`
	// 本次管控预检是否通过。true 表示通过；预检不启动 Collector，也不替代目标开源版本运行后的配置兼容性验证。
	//
	// example:
	//
	// true
	Valid *bool `json:"valid,omitempty" xml:"valid,omitempty"`
}

func (s UpdateManagedCollectorResponseBodyValidation) String() string {
	return dara.Prettify(s)
}

func (s UpdateManagedCollectorResponseBodyValidation) GoString() string {
	return s.String()
}

func (s *UpdateManagedCollectorResponseBodyValidation) GetListenersChange() *bool {
	return s.ListenersChange
}

func (s *UpdateManagedCollectorResponseBodyValidation) GetPodReplacement() *bool {
	return s.PodReplacement
}

func (s *UpdateManagedCollectorResponseBodyValidation) GetValid() *bool {
	return s.Valid
}

func (s *UpdateManagedCollectorResponseBodyValidation) SetListenersChange(v bool) *UpdateManagedCollectorResponseBodyValidation {
	s.ListenersChange = &v
	return s
}

func (s *UpdateManagedCollectorResponseBodyValidation) SetPodReplacement(v bool) *UpdateManagedCollectorResponseBodyValidation {
	s.PodReplacement = &v
	return s
}

func (s *UpdateManagedCollectorResponseBodyValidation) SetValid(v bool) *UpdateManagedCollectorResponseBodyValidation {
	s.Valid = &v
	return s
}

func (s *UpdateManagedCollectorResponseBodyValidation) Validate() error {
	return dara.Validate(s)
}
