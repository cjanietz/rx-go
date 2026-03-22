package plan

import (
	"reflect"
	"sync"
)

var planCache sync.Map

func Load(t reflect.Type) (*TypePlan, error) {
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if cached, ok := planCache.Load(t); ok {
		return cached.(*TypePlan), nil
	}

	plan, err := Build(t)
	if err != nil {
		return nil, err
	}

	actual, _ := planCache.LoadOrStore(t, plan)
	return actual.(*TypePlan), nil
}
