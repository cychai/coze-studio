/*
 * Copyright 2025 coze-dev Authors
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

import {
  type CSSProperties,
  type Dispatch,
  type FormEvent,
  type KeyboardEvent,
  type SetStateAction,
  useEffect,
  useRef,
  useState,
} from 'react';
import { useParams } from 'react-router-dom';

import { MdBoxLazy } from '@coze-arch/bot-md-box-adapter/lazy';

import './web-app.less';

type Role = 'assistant' | 'user';

interface PublicConfig {
  slug: string;
  bot_id: string;
  title?: string;
  description?: string;
  welcome_text?: string;
  avatar_url?: string;
  primary_color?: string;
  rate_limit_per_minute?: number;
}

interface ApiResponse<T> {
  code?: number;
  msg?: string;
  data?: T;
}

interface ChatMessage {
  id: string;
  role: Role;
  content: string;
  streaming?: boolean;
}

const API_CONNECTOR_ID = '1024';
const VERBOSE_MESSAGE_TYPES = new Set([
  'knowledge_recall',
  'time_capsule_recall',
  'multi_agents_jump_to_agent',
  'multi_agents_backwards',
  'generate_answer_finish',
  'stream_plugin_finish',
  'interrupt',
  'hook_call',
]);

const makeID = () =>
  typeof crypto !== 'undefined' && crypto.randomUUID
    ? crypto.randomUUID()
    : `${Date.now()}-${Math.random()}`;

const safeJSONParse = (value: string): unknown => {
  try {
    return JSON.parse(value);
  } catch {
    return undefined;
  }
};

const isRecord = (value: unknown): value is Record<string, unknown> =>
  typeof value === 'object' && value !== null;

const isVerboseContent = (value: unknown) => {
  if (!isRecord(value)) {
    return false;
  }
  const msgType = value.msg_type;
  if (typeof msgType === 'string' && VERBOSE_MESSAGE_TYPES.has(msgType)) {
    return true;
  }
  return value.verbose_type === 'knowledge' && Array.isArray(value.chunks);
};

const isVerboseText = (value: string) => {
  const trimmed = value.trim();
  if (!trimmed.startsWith('{')) {
    return false;
  }
  return isVerboseContent(safeJSONParse(trimmed));
};

const stringValue = (value: unknown) => {
  if (typeof value === 'string') {
    return value;
  }
  if (Array.isArray(value)) {
    return value
      .map(item => {
        if (typeof item === 'string') {
          return item;
        }
        if (isRecord(item) && typeof item.text === 'string') {
          return item.text;
        }
        if (isRecord(item) && typeof item.content === 'string') {
          return item.content;
        }
        return '';
      })
      .join('');
  }
  return '';
};

const normalizeAnswerText = (value: unknown) => {
  const text = stringValue(value);
  if (!text || isVerboseText(text)) {
    return '';
  }
  return text;
};

const appendMessageContent = (
  setMessages: Dispatch<SetStateAction<ChatMessage[]>>,
  messageID: string,
  content: string,
) => {
  if (!content) {
    return;
  }
  setMessages(prev =>
    prev.map(item =>
      item.id === messageID
        ? { ...item, content: `${item.content}${content}` }
        : item,
    ),
  );
};

const parseSSE = (
  buffer: string,
  onEvent: (event: string, data: string) => void,
) => {
  let nextBuffer = buffer;
  let idx = nextBuffer.indexOf('\n\n');
  while (idx >= 0) {
    const raw = nextBuffer.slice(0, idx);
    nextBuffer = nextBuffer.slice(idx + 2);
    let event = 'message';
    const data: string[] = [];
    for (const line of raw.split('\n')) {
      if (line.startsWith('event:')) {
        event = line.slice(6).trim();
      } else if (line.startsWith('data:')) {
        data.push(line.slice(5).trimStart());
      }
    }
    const payload = data.join('\n');
    if (payload) {
      onEvent(event, payload);
    }
    idx = nextBuffer.indexOf('\n\n');
  }
  return nextBuffer;
};

export default function WebAppPage() {
  const { slug = '' } = useParams();
  const [config, setConfig] = useState<PublicConfig>();
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [input, setInput] = useState('');
  const [status, setStatus] = useState('');
  const [running, setRunning] = useState(false);
  const [error, setError] = useState('');
  const conversationIDRef = useRef('');
  const currentChatIDRef = useRef('');
  const aborterRef = useRef<AbortController | null>(null);
  const answerContentRef = useRef('');
  const messagesRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    document.body.classList.add('coze-web-app-body');
    document.documentElement.classList.add('coze-web-app-html');
    return () => {
      document.body.classList.remove('coze-web-app-body');
      document.documentElement.classList.remove('coze-web-app-html');
    };
  }, []);

  useEffect(() => {
    const key = `coze_web_app_conversation_${slug}`;
    conversationIDRef.current = localStorage.getItem(key) || '';
  }, [slug]);

  useEffect(() => {
    messagesRef.current?.scrollTo({
      top: messagesRef.current.scrollHeight,
      behavior: 'smooth',
    });
  }, [messages]);

  useEffect(() => {
    if (!slug) {
      return;
    }
    const loadConfig = async () => {
      try {
        const response = await fetch(
          `/api/web-app/public/${encodeURIComponent(slug)}/config`,
        );
        const result = (await response.json()) as ApiResponse<PublicConfig>;
        if (!response.ok || result.code) {
          throw new Error(result.msg || '加载失败');
        }
        const nextConfig = result.data;
        if (!nextConfig) {
          throw new Error('应用配置为空');
        }
        setConfig(nextConfig);
        document.title = nextConfig.title || 'Coze Web App';
        if (nextConfig.primary_color) {
          document.documentElement.style.setProperty(
            '--web-app-primary',
            nextConfig.primary_color,
          );
        }
        if (nextConfig.welcome_text) {
          setMessages([
            {
              id: 'welcome',
              role: 'assistant',
              content: nextConfig.welcome_text,
            },
          ]);
        }
      } catch (e) {
        setError(e instanceof Error ? e.message : '当前应用不可用');
      }
    };
    void loadConfig();
  }, [slug]);

  const handlePayload = (event: string, data: string, assistantID: string) => {
    if (data === '[DONE]') {
      return;
    }
    const payload = safeJSONParse(data);
    if (!isRecord(payload)) {
      appendMessageContent(setMessages, assistantID, data);
      answerContentRef.current += data;
      return;
    }

    const conversationID = payload.conversation_id;
    if (conversationID) {
      conversationIDRef.current = String(conversationID);
      localStorage.setItem(
        `coze_web_app_conversation_${slug}`,
        conversationIDRef.current,
      );
    }

    if (event.includes('chat') && payload.id) {
      currentChatIDRef.current = String(payload.id);
    }
    if (payload.chat_id) {
      currentChatIDRef.current = String(payload.chat_id);
    }

    const message = isRecord(payload.message) ? payload.message : payload;
    const messageType = message.type;
    if (
      messageType === 'verbose' ||
      messageType === 'knowledge' ||
      isVerboseContent(message)
    ) {
      return;
    }

    const isDelta = event.includes('message.delta') || event === 'message';
    const isCompleted = event.includes('message.completed');
    if (!isDelta && !isCompleted) {
      return;
    }

    const delta = isRecord(payload.delta) ? payload.delta : undefined;
    const content = normalizeAnswerText(
      delta?.content ?? message.content ?? payload.content,
    );
    if (!content) {
      return;
    }

    if (isCompleted && answerContentRef.current) {
      return;
    }
    answerContentRef.current += content;
    appendMessageContent(setMessages, assistantID, content);
  };

  const send = async () => {
    const text = input.trim();
    if (!text || running || !slug) {
      return;
    }

    const assistantID = makeID();
    setInput('');
    setError('');
    setRunning(true);
    setStatus('生成中...');
    currentChatIDRef.current = '';
    answerContentRef.current = '';
    const aborter = new AbortController();
    aborterRef.current = aborter;
    setMessages(prev => [
      ...prev,
      { id: makeID(), role: 'user', content: text },
      { id: assistantID, role: 'assistant', content: '', streaming: true },
    ]);

    try {
      const payload: Record<string, string> = {
        content: text,
        request_id: makeID(),
      };
      if (conversationIDRef.current) {
        payload.conversation_id = conversationIDRef.current;
      }
      const response = await fetch(
        `/api/web-app/public/${encodeURIComponent(slug)}/chat`,
        {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(payload),
          signal: aborter.signal,
        },
      );
      if (!response.ok || !response.body) {
        const message = await response.text();
        throw new Error(message || `HTTP ${response.status}`);
      }
      const reader = response.body.getReader();
      const decoder = new TextDecoder();
      let buffer = '';
      while (true) {
        const { done, value } = await reader.read();
        if (done) {
          break;
        }
        buffer = parseSSE(
          buffer + decoder.decode(value, { stream: true }),
          (event, data) => handlePayload(event, data, assistantID),
        );
      }
      if (!answerContentRef.current) {
        appendMessageContent(setMessages, assistantID, '（无回复）');
      }
    } catch (e) {
      if (e instanceof Error && e.name !== 'AbortError') {
        appendMessageContent(
          setMessages,
          assistantID,
          `\n[请求失败] ${e.message}`,
        );
      }
    } finally {
      aborterRef.current = null;
      setRunning(false);
      setStatus('');
      setMessages(prev =>
        prev.map(item =>
          item.id === assistantID ? { ...item, streaming: false } : item,
        ),
      );
    }
  };

  const stop = async () => {
    aborterRef.current?.abort();
    const chatID = currentChatIDRef.current;
    const conversationID = conversationIDRef.current;
    if (!chatID || !conversationID) {
      return;
    }
    try {
      await fetch(
        `/api/web-app/public/${encodeURIComponent(slug)}/chat/cancel`,
        {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            chat_id: chatID,
            conversation_id: conversationID,
          }),
        },
      );
    } catch {
      // ignore cancel failure
    }
  };

  const onSubmit = (event: FormEvent) => {
    event.preventDefault();
    void send();
  };

  const onKeyDown = (event: KeyboardEvent<HTMLTextAreaElement>) => {
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault();
      void send();
    }
  };

  const title = config?.title || 'Coze Web App';
  const avatarText = title.slice(0, 2).toUpperCase();

  const pageStyle = {
    '--web-app-primary': config?.primary_color || '#4f46e5',
  } as CSSProperties;

  return (
    <div className="coze-web-app-page" style={pageStyle}>
      <section className="coze-web-app-chat">
        <header className="coze-web-app-header">
          <div className="coze-web-app-avatar">
            {config?.avatar_url ? (
              <img alt={title} src={config.avatar_url} />
            ) : (
              avatarText
            )}
          </div>
          <div className="coze-web-app-header-text">
            <div className="coze-web-app-title">{title}</div>
            <div className="coze-web-app-desc">
              {config?.description || '匿名文本聊天'}
            </div>
          </div>
        </header>

        <main className="coze-web-app-messages" ref={messagesRef}>
          {error ? (
            <div className="coze-web-app-msg assistant">
              <div className="coze-web-app-bubble">当前应用不可用：{error}</div>
            </div>
          ) : null}
          {messages.map(message => (
            <div
              className={`coze-web-app-msg ${message.role}`}
              key={message.id}
            >
              <div className="coze-web-app-bubble">
                {message.role === 'assistant' ? (
                  <MdBoxLazy
                    markDown={message.content}
                    autoFixSyntax={{
                      autoFixEnding: Boolean(message.streaming),
                    }}
                    showIndicator={Boolean(message.streaming)}
                    smooth={Boolean(message.streaming)}
                    imageOptions={{ forceHttps: false }}
                  />
                ) : (
                  message.content
                )}
              </div>
            </div>
          ))}
        </main>

        <div className="coze-web-app-status">{status}</div>
        <form className="coze-web-app-input-bar" onSubmit={onSubmit}>
          <textarea
            value={input}
            disabled={Boolean(error)}
            placeholder="请输入你的问题，Enter 发送，Shift+Enter 换行"
            onChange={event => setInput(event.target.value)}
            onKeyDown={onKeyDown}
          />
          {running ? (
            <button className="stop" type="button" onClick={() => void stop()}>
              停止
            </button>
          ) : (
            <button type="submit" disabled={Boolean(error) || !input.trim()}>
              发送
            </button>
          )}
        </form>
      </section>
      <div className="coze-web-app-debug">
        bot_id=
        {config?.bot_id ||
          new URLSearchParams(location.search).get('bot_id') ||
          '-'}{' '}
        · connector_id=
        {new URLSearchParams(location.search).get('connector_id') ||
          API_CONNECTOR_ID}
      </div>
    </div>
  );
}
