package opsocket

import (
	"errors"
	"fmt"
	"reflect"
)

type controllerDefinition struct {
	name       string
	methods    map[string]*controllerMethod
	controller any
}

type controllerType struct {
	name     string
	handler  reflect.Value
	reqType  reflect.Type
	respType reflect.Type
}

type controllerMethod struct {
	name    string
	hasReq  bool
	hasRes  bool
	call    func(*Ctx, any) (any, error)
	reqType reflect.Type
	resType reflect.Type
}

func Controller(namespace string, ctrl any) (*controllerDefinition, error) {
	v := reflect.ValueOf(ctrl)
	t := reflect.TypeOf(ctrl)

	if t.Kind() != reflect.Pointer || t.Elem().Kind() != reflect.Struct {
		return nil, fmt.Errorf("opsocket: controller %s must be pointer to struct", namespace)
	}

	def := &controllerDefinition{
		name:    namespace,
		methods: make(map[string]*controllerMethod),
	}

	for i := 0; i < t.NumMethod(); i++ {
		m := t.Method(i)

		op, err := compileOperation(m, v)
		if err != nil {
			return nil, fmt.Errorf(
				"opsocket: controller %s.%s: %w",
				namespace, m.Name, err,
			)
		}

		def.methods[m.Name] = op
	}

	if len(def.methods) == 0 {
		return nil, fmt.Errorf(
			"opsocket: controller %s has no valid methods",
			namespace,
		)
	}

	return def, nil
}

func compileOperation(
	m reflect.Method,
	receiver reflect.Value,
) (*controllerMethod, error) {

	mt := m.Type

	numIn := mt.NumIn() - 1
	numOut := mt.NumOut()

	if numIn < 1 || numIn > 2 {
		return nil, errors.New("invalid parameter count")
	}

	ctxType := mt.In(1)
	if ctxType != reflect.TypeOf((*Ctx)(nil)) {
		return nil, errors.New("first parameter must be *opsocket.Ctx")
	}

	hasReq := numIn == 2
	// var reqType reflect.Type
	// if hasReq {
	// 	reqType = mt.In(2)
	// }

	hasRes := false

	switch numOut {
	case 1:
		if mt.Out(0) != reflect.TypeOf((*error)(nil)).Elem() {
			return nil, errors.New("single return must be error")
		}
	case 2:
		if mt.Out(1) != reflect.TypeOf((*error)(nil)).Elem() {
			return nil, errors.New("second return must be error")
		}
		hasRes = true
	default:
		return nil, errors.New("invalid return count")
	}

	// --- bind fast call ---
	fn := m.Func

	method := &controllerMethod{
		name:   m.Name,
		hasReq: hasReq,
		hasRes: hasRes,
	}

	method.call = func(c *Ctx, req any) (any, error) {
		args := []reflect.Value{receiver, reflect.ValueOf(c)}

		if hasReq {
			args = append(args, reflect.ValueOf(req))
		}

		out := fn.Call(args)

		if hasRes {
			if err, _ := out[1].Interface().(error); err != nil {
				return nil, err
			}
			return out[0].Interface(), nil
		}

		if err, _ := out[0].Interface().(error); err != nil {
			return nil, err
		}

		return nil, nil
	}

	return method, nil
}
