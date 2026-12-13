//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package interceptor

import (
	"fmt"

	"github.com/google/wire"
	controllermethods "go.microcore.dev/controller-sdk/grpc/interceptor/methods"
)

type Options struct {
	Methods controllermethods.Methods
}

func Init(opts *Options) (Interceptor, error) {
	wire.Build(
		newInterceptor,
	)
	return nil, nil
}

func newInterceptor(
	opts *Options,
) (Interceptor, error) {
	i, err := NewInterceptor(
		&Config{
			Methods: opts.Methods,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("new controller grpc interceptor: %w", err)
	}

	return i, nil
}
