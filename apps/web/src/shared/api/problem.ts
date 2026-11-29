/** RFC 9457 problem document returned by the API (API guidelines §4). */
export interface Problem {
  type: string;
  title: string;
  status: number;
  detail?: string;
  code: string;
  request_id: string;
  errors?: { field: string; code: string; message?: string }[];
}

export function isProblem(v: unknown): v is Problem {
  return typeof v === 'object' && v !== null && 'code' in v && 'status' in v;
}

/** Error thrown by feature API hooks; `code` selects the UI message (`errors.<code>`). */
export class ApiError extends Error {
  readonly code: string;
  readonly status: number;
  readonly fields: Problem['errors'];

  constructor(problem: Problem | undefined, status: number) {
    super(problem?.code ?? 'network_error');
    this.code = problem?.code ?? (status >= 500 ? 'internal_error' : 'network_error');
    this.status = status;
    this.fields = problem?.errors;
  }
}

/** Throws ApiError unless the openapi-fetch result has data or an empty success. */
export function unwrap<T>(r: { data?: T; error?: unknown; response: Response }): T {
  if (r.response.ok) return r.data as T;
  throw new ApiError(isProblem(r.error) ? r.error : undefined, r.response.status);
}
