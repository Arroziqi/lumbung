// Package kernel holds small, pure, business-agnostic primitives shared by all modules
// (money, quantity, calendar, ids, actor, apperr). Kernel packages MUST NOT import
// anything else from this repository and MUST NOT perform I/O. See
// docs/03-architecture/backend-architecture.md §1.
package kernel
