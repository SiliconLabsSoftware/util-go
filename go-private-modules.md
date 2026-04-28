## **Making a Private Git Repo a Go Module**

#### **Assumption**
- Go module code already exists in a private Git repository

---

#### **Module Naming**
- The module name must match the Git repository path:
  ```go
  module github.com/<username>/<repo-name>
  ```

- Example:
  ```go
  module github.com/SiliconLabsSoftware/util-go
  ```

- At this point, your Git repository is already a **Go module**

---

#### **Versioning (With Tags)**
- Go uses **Git tags** (following semantic versioning) as module versions
- Example tag:
  ```
  v0.1.0
  ```

- Getting the latest version:
  - Fetches the **latest tagged release**

---

#### **Versioning (Without Tags)**
- If no tags exist, Go uses the latest commit
- Automatically generates a **pseudo-version**:
  ```
  v0.0.0-<timestamp>-<commit-hash>
  ```

- Example:
  ```
  v0.0.0-20260427120000-abcdef123456
  ```

---

## **Accessing / Fetching a Private Go Module**

#### **Setting `GOPRIVATE`**
- Tells Go which modules are **private**
- Prevents use of:
  - Public Go proxy
  - Public checksum database

- Example:
  ```bash
  go env -w GOPRIVATE=github.com/SiliconLabsSoftware/*
  ```

---

#### **Fetching the Module**
- Works like any public module:
  ```bash
  go get github.com/SiliconLabsSoftware/util-go
  ```

---

#### **Importing in Code**
```go
import "github.com/SiliconLabsSoftware/util-go"
```

---

#### **Ensuring Repository Access**

##### **Use SSH (Recommended)**
- Configure Git to use SSH instead of HTTPS:
  ```bash
  git config --global url."ssh://git@github.com/".insteadOf "https://github.com/"
  ```

---

##### **CI Environment (Using Token)**
- Example using a GitHub token:
  ```bash
  git config --global url."https://x-access-token:${TOKEN}@github.com/SiliconLabsSoftware/util-go".insteadOf "https://github.com/SiliconLabsSoftware/util-go"
  ```

---

## **Go Workspaces**

https://go.dev/doc/tutorial/workspaces

This repository includes a [`go.work.example`](go.work.example) you can copy to `go.work` and adapt for local paths

#### **What It Is**
- Allows working with **multiple Go modules locally**
- Useful for developing across repositories without publishing changes

---

#### **How It Works**
- Acts like `replace` directives in `go.mod`
- But scoped locally via a `go.work` file (not committed per module)

---

#### **Key Benefit**
- Enables seamless multi-module development

---

### Silicon Labs Private Go Modules

 - `github.com/SiliconLabsSoftware/util-go` - Generic Silabs Go utilities, previously part of `wing-go`

-  `github.com/SiliconLabsSoftware/sdm/client-go` - Go client for Simplicity Device Manager, previously part of `wing-go`

- `github.com/SiliconLabsSoftware/ai-go` - Silabs AI Utilities

 