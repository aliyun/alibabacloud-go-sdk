// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateJobContext interface {
	dara.Model
	String() string
	GoString() string
	SetUpdateJobFields(v []*UpdateJobField) *UpdateJobContext
	GetUpdateJobFields() []*UpdateJobField
}

type UpdateJobContext struct {
	// The array of UpdateJob asynchronous operation records. Only the most recent record of each operation type is returned.
	//
	// example:
	//
	// [
	//
	// 	{
	//
	// 		"Status": "Succeeded",
	//
	// 		"Field": "HotReplace",
	//
	// 		"OperationId": "operxxx",
	//
	// 		"ReasonMessage": "",
	//
	// 		"ExpectedValue": "[\"dlcxxx-master-0\",\"dlcxxx-worker-0\"]",
	//
	// 		"ReasonCode": "Completed"
	//
	// 	}
	//
	// ]
	UpdateJobFields []*UpdateJobField `json:"UpdateJobFields,omitempty" xml:"UpdateJobFields,omitempty" type:"Repeated"`
}

func (s UpdateJobContext) String() string {
	return dara.Prettify(s)
}

func (s UpdateJobContext) GoString() string {
	return s.String()
}

func (s *UpdateJobContext) GetUpdateJobFields() []*UpdateJobField {
	return s.UpdateJobFields
}

func (s *UpdateJobContext) SetUpdateJobFields(v []*UpdateJobField) *UpdateJobContext {
	s.UpdateJobFields = v
	return s
}

func (s *UpdateJobContext) Validate() error {
	if s.UpdateJobFields != nil {
		for _, item := range s.UpdateJobFields {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
