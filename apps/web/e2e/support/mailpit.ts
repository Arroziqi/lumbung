import { expect, request } from '@playwright/test';

// Reads mail captured by Mailpit (ADR-0017) through its HTTP API.
// Local: `mailpit` on its defaults; CI: a service container (ADR-0020).
const mailpitURL = process.env.E2E_MAILPIT_URL ?? 'http://localhost:8025';

interface MessageSummary {
  ID: string;
  Subject: string;
}

interface Message {
  Subject: string;
  Text: string;
}

/** Waits for the newest email to `to` and returns it. Sending is asynchronous (SRS-NTF-003). */
export async function latestEmailTo(to: string): Promise<Message> {
  const api = await request.newContext({ baseURL: mailpitURL });
  try {
    let id: string | undefined;
    await expect
      .poll(
        async () => {
          const res = await api.get('/api/v1/search', { params: { query: `to:"${to}"`, limit: '1' } });
          expect(res.ok(), `Mailpit search failed (${res.status()}); is Mailpit running at ${mailpitURL}?`).toBe(true);
          const body = (await res.json()) as { messages: MessageSummary[] };
          id = body.messages[0]?.ID;
          return id;
        },
        { message: `no email to ${to} in Mailpit`, timeout: 15_000 },
      )
      .toBeTruthy();
    const res = await api.get(`/api/v1/message/${id}`);
    expect(res.ok()).toBe(true);
    return (await res.json()) as Message;
  } finally {
    await api.dispose();
  }
}

/** The reset link `{WEB_BASE_URL}/reset-password#t=<token>` from a reset email. */
export function resetLinkFrom(message: Message): string {
  const link = /https?:\/\/\S+?\/reset-password#t=[^\s"<>)]+/.exec(message.Text)?.[0];
  expect(link, 'reset email has no reset link').toBeTruthy();
  return link as string;
}

/** The invitation link `{WEB_BASE_URL}/invite#t=<token>` from an invitation email. */
export function inviteLinkFrom(message: Message): string {
  const link = /https?:\/\/\S+?\/invite#t=[^\s"<>)]+/.exec(message.Text)?.[0];
  expect(link, 'invitation email has no invitation link').toBeTruthy();
  return link as string;
}
