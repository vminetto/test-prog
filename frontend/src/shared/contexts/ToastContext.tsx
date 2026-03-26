import { createContext, useCallback, useContext, useMemo, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import styled, { keyframes } from 'styled-components';

type ToastType = 'error' | 'success' | 'info';

interface ToastItem {
  id: string;
  message: string;
  type: ToastType;
}

interface ToastApi {
  error: (message: string) => void;
  success: (message: string) => void;
  info: (message: string) => void;
}

const ToastContext = createContext<ToastApi>({} as ToastApi);

const DURATION = 4500;

export function ToastProvider({ children }: { children: ReactNode }) {
  const [toasts, setToasts] = useState<ToastItem[]>([]);
  const counter = useRef(0);

  const add = useCallback((message: string, type: ToastType) => {
    const id = `${Date.now()}-${counter.current++}`;
    setToasts(prev => [...prev, { id, message, type }]);
    setTimeout(() => setToasts(prev => prev.filter(t => t.id !== id)), DURATION);
  }, []);

  const dismiss = useCallback((id: string) => {
    setToasts(prev => prev.filter(t => t.id !== id));
  }, []);

  const toast = useMemo<ToastApi>(() => ({
    error: msg => add(msg, 'error'),
    success: msg => add(msg, 'success'),
    info: msg => add(msg, 'info'),
  }), [add]);

  return (
    <ToastContext.Provider value={toast}>
      {children}
      <Container>
        {toasts.map(t => (
          <Toast key={t.id} $type={t.type}>
            <Message>{t.message}</Message>
            <Close onClick={() => dismiss(t.id)} aria-label="Fechar">✕</Close>
          </Toast>
        ))}
      </Container>
    </ToastContext.Provider>
  );
}

export const useToast = () => useContext(ToastContext);

const slideIn = keyframes`
  from { transform: translateY(8px); opacity: 0; }
  to   { transform: translateY(0);   opacity: 1; }
`;

const Container = styled.div`
  position: fixed;
  bottom: 24px;
  right: 24px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  z-index: 9999;
  pointer-events: none;
`;

const accentColor: Record<ToastType, string> = {
  error: '#D32F2F',
  success: '#2E7D32',
  info: '#121212',
};

const Toast = styled.div<{ $type: ToastType }>`
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 14px 16px;
  min-width: 280px;
  max-width: 420px;
  background: #fff;
  border: 1px solid #E5E5E5;
  border-left: 3px solid ${({ $type }) => accentColor[$type]};
  border-radius: 8px;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.08);
  animation: ${slideIn} 0.2s ease;
  pointer-events: all;
`;

const Message = styled.span`
  font-size: 14px;
  color: #121212;
  line-height: 1.5;
  flex: 1;
`;

const Close = styled.button`
  background: none;
  border: none;
  cursor: pointer;
  font-size: 12px;
  color: #888;
  padding: 2px;
  line-height: 1;
  flex-shrink: 0;
  transition: color 0.15s;

  &:hover { color: #121212; }
`;
