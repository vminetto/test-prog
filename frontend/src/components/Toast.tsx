import { useState, useEffect } from 'react';

type ToastType = 'success' | 'error' | 'info';

interface ToastMessage {
  id: number;
  message: string;
  type: ToastType;
}

let listeners: ((toasts: ToastMessage[]) => void)[] = [];
let queue: ToastMessage[] = [];
let nextId = 0;

export function toast(message: string, type: ToastType = 'info') {
  const id = nextId++;
  queue = [...queue, { id, message, type }];
  listeners.forEach((fn) => fn(queue));
  setTimeout(() => {
    queue = queue.filter((t) => t.id !== id);
    listeners.forEach((fn) => fn(queue));
  }, 3500);
}

const colors: Record<ToastType, string> = {
  success: '#10b981',
  error: '#ef4444',
  info: '#4f46e5',
};

export default function Toast() {
  const [messages, setMessages] = useState<ToastMessage[]>([]);

  useEffect(() => {
    listeners.push(setMessages);
    return () => {
      listeners = listeners.filter((l) => l !== setMessages);
    };
  }, []);

  if (!messages.length) return null;

  return (
    <div
      style={{
        position: 'fixed',
        bottom: 24,
        right: 24,
        zIndex: 9999,
        display: 'flex',
        flexDirection: 'column',
        gap: 8,
      }}
    >
      {messages.map((m) => (
        <div
          key={m.id}
          style={{
            padding: '12px 20px',
            borderRadius: 8,
            color: 'white',
            fontWeight: 500,
            fontSize: 14,
            boxShadow: '0 4px 16px rgba(0,0,0,0.2)',
            background: colors[m.type],
            maxWidth: 360,
            animation: 'toastIn 0.2s ease',
          }}
        >
          {m.message}
        </div>
      ))}
    </div>
  );
}
