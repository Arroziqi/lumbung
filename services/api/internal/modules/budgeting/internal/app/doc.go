// Package app holds use cases (one file each, Execute(ctx, Cmd)) and ports (interfaces
// implemented by adapters). It imports domain, kernel, platform/database, platform/events
// and other modules' public contracts; never adapters, net/http or pgx.
package app
