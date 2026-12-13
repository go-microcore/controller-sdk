// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package context

import (
	"context"
)

type (
	controllerContextKey struct{}

	// Context stores controller operation data.
	Context struct {
		Service   string
		Namespace string
		Resource  string
		Action    string
	}
)

// SetContext stores controller data in the context.
func SetContext(
	ctx context.Context,
	data *Context,
) context.Context {
	return context.WithValue(
		ctx,
		controllerContextKey{},
		data,
	)
}

// GetContext returns controller data attached to the context.
func GetContext(
	ctx context.Context,
) (*Context, bool) {
	data, ok := ctx.Value(controllerContextKey{}).(*Context)
	return data, ok
}
