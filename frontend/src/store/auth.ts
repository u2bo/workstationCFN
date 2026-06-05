import { create } from "zustand";
import type { ApiUser } from "../types";
import { getStoredToken, setStoredToken } from "../api/client";

interface AuthState {
  token: string;
  user: ApiUser | null;
  setSession: (token: string, user: ApiUser) => void;
  clearSession: () => void;
}

export const useAuthStore = create<AuthState>((set) => ({
  token: getStoredToken(),
  user: null,
  setSession: (token, user) => {
    setStoredToken(token);
    set({ token, user });
  },
  clearSession: () => {
    setStoredToken("");
    set({ token: "", user: null });
  }
}));
