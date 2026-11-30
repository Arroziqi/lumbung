// Public API of the budgeting feature (frontend architecture §2.1). Other code imports only
// from this file. Mirrors the backend module of the same name.
export { budgetKeys, useBudget } from './api/budgets';
export { periodIn } from './model/period';
export { BudgetPage } from './ui/budget-page';
