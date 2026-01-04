# Multi-Tenancy Rules - System-Wide Enforcement

## 🎯 Global Rule

**Everything that is unique in the system must be unique only within the scope of `accountId`.**

Uniqueness is **never global**, it must always be **composite**:
```
(accountId + unique_field)
```

## 📋 Domain Rules

### 1. Entity Uniqueness
- All domain entities (projects, rules, integrations, configs, keys, resources, etc.) **can be duplicated across different accounts**, but **must never be duplicated inside the same account**.
- All database constraints **must use composite unique indexes** including `accountId`.
- All queries, mutations, validations, and filters **must always include `accountId`**.

### 2. Database Constraints
- ✅ **Required**: All unique constraints must be composite: `UNIQUE(account_id, field_name)`
- ✅ **Required**: All foreign keys must reference entities within the same account context
- ✅ **Required**: All indexes should include `account_id` for performance

### 3. Query Patterns
- ✅ **Required**: All SELECT queries must filter by `account_id`
- ✅ **Required**: All INSERT/UPDATE/DELETE operations must include `account_id`
- ✅ **Required**: All repository methods must accept `accountId` as parameter or extract from context

## 👤 Exception — User Identity

**Users do NOT follow account-based uniqueness.**

- Users must be **globally unique** based on **social login identity** (e.g., Google/Gmail).
- Use `provider` + `provider_user_id` (or email) as the **global unique key**.
- A single user **may belong to multiple `accountId`s**.
- User identity is global; account membership is relational.

### User Uniqueness Pattern
```sql
-- Users table
UNIQUE(email)
UNIQUE(google_id)
-- NOT: UNIQUE(account_id, email) ❌
```

## 🔒 Mandatory Backend Requirements

### 1. Account ID Extraction
- `accountId` must come from **JWT claims or a required request header** (`X-Account-Id`)
- Backend **must validate user–account ownership** before any operation
- Never trust frontend-only validations
- All service layers must enforce tenant isolation

### 2. Middleware Pattern
```go
// AccountScopingMiddleware MUST be applied after AuthMiddleware
// Validates:
// 1. X-Account-Id header is present
// 2. User is a member of the account
// 3. Injects accountId into context
```

### 3. Repository Pattern
```go
func (r *repository) Create(ctx context.Context, entity *Entity) error {
    // 1. Extract accountId from context
    accountID, err := middleware.GetAccountIDFromContext(ctx)
    if err != nil {
        return fmt.Errorf("account ID required: %w", err)
    }
    
    // 2. Ensure entity.accountId matches context
    if entity.AccountID != accountID {
        return domain.NewAppError(domain.ErrCodeValidation, "Account ID mismatch")
    }
    
    // 3. Execute operation with accountId
    // ...
}

func (r *repository) GetByID(ctx context.Context, id uuid.UUID) (*Entity, error) {
    // 1. Extract accountId from context
    accountID, err := middleware.GetAccountIDFromContext(ctx)
    if err != nil {
        return nil, fmt.Errorf("account ID required: %w", err)
    }
    
    // 2. Query with accountId filter
    query := `SELECT * FROM entities WHERE id = $1 AND account_id = $2`
    // ...
}
```

### 4. Service Layer Pattern
```go
func (s *service) CreateEntity(ctx context.Context, req CreateRequest) (*Entity, error) {
    // 1. Extract accountId from context
    accountID, err := middleware.GetAccountIDFromContext(ctx)
    if err != nil {
        return nil, err
    }
    
    // 2. Validate user has access to account
    // (Already validated by middleware, but double-check for critical operations)
    
    // 3. Set accountId on entity
    entity.AccountID = accountID
    
    // 4. Validate uniqueness within account
    existing, err := s.repo.GetByName(ctx, accountID, req.Name)
    if err == nil && existing != nil {
        return nil, domain.NewAppError(domain.ErrCodeValidation, "Name already exists in this account")
    }
    
    // 5. Create entity
    return s.repo.Create(ctx, entity)
}
```

## ❌ Forbidden Patterns

### Database
- ❌ Global uniqueness without `accountId` (except users)
  ```sql
  -- ❌ WRONG
  UNIQUE(name)
  
  -- ✅ CORRECT
  UNIQUE(account_id, name)
  ```

### Queries
- ❌ Queries without `accountId` filters
  ```sql
  -- ❌ WRONG
  SELECT * FROM projects WHERE id = $1
  
  -- ✅ CORRECT
  SELECT * FROM projects WHERE id = $1 AND account_id = $2
  ```

### Access Control
- ❌ Cross-account data access
- ❌ Trusting frontend-provided `accountId` without validation
- ❌ Allowing operations without account context

### User Management
- ❌ Duplicated users for the same social login
  ```sql
  -- ❌ WRONG: Multiple users with same email
  INSERT INTO users (email, account_id) VALUES ('user@example.com', 'account-1')
  INSERT INTO users (email, account_id) VALUES ('user@example.com', 'account-2')
  
  -- ✅ CORRECT: Single user, multiple account memberships
  INSERT INTO users (email) VALUES ('user@example.com')
  INSERT INTO account_members (account_id, user_id) VALUES ('account-1', 'user-id')
  INSERT INTO account_members (account_id, user_id) VALUES ('account-2', 'user-id')
  ```

## ✅ Current Implementation Status

### Database Constraints (Verified)
- ✅ `projects`: `UNIQUE(account_id, slug)`
- ✅ `groups`: `UNIQUE(account_id, name)`
- ✅ `account_members`: `UNIQUE(account_id, user_id)`
- ✅ `group_accounts`: `UNIQUE(group_id, account_id)`
- ✅ `mcp_keys`: `UNIQUE(account_id, name)` (via migration 012)
- ✅ `folders`: `UNIQUE(account_id, path)` (via migration 012)
- ✅ `rules`: `UNIQUE(account_id, path)` (via migration 012)
- ✅ `users`: `UNIQUE(email)`, `UNIQUE(google_id)` (global - correct)
- ✅ `accounts`: `UNIQUE(slug)` (global - correct)

### Middleware (Verified)
- ✅ `AccountScopingMiddleware` validates `X-Account-Id` header
- ✅ Validates user-account membership (IDOR protection)
- ✅ Injects `accountId` into context
- ✅ Applied to all protected routes

### Frontend (Verified)
- ✅ `X-Account-Id` header injected in all API requests
- ✅ Account context management in place
- ✅ Blocking requests without account context on non-auth routes

## 🔍 Verification Checklist

### For New Code
- [ ] Database constraint includes `account_id` in composite unique index
- [ ] Repository methods extract `accountId` from context
- [ ] All queries filter by `account_id`
- [ ] Service layer validates account ownership
- [ ] Handler uses `AccountScopingMiddleware`
- [ ] Frontend sends `X-Account-Id` header
- [ ] No global uniqueness (except users)

### For Refactors
- [ ] Review all unique constraints
- [ ] Review all repository queries
- [ ] Review all service validations
- [ ] Review all handler middleware
- [ ] Review all frontend API calls

## 📚 References

- [Multi-Tenancy Enforcement Plan](./MULTI_TENANCY_ENFORCEMENT.md)
- [Migration 012: Account-Scoped Uniqueness](../migrations/012_enforce_account_scoped_uniqueness.sql)
- [Account Scoping Middleware](../internal/api/middleware/account_scoping.go)

