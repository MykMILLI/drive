const name: string = window.Drive.Name || "Drive";
const disableExternal: boolean = window.Drive.DisableExternal;
const disableUsedPercentage: boolean = window.Drive.DisableUsedPercentage;
const baseURL: string = window.Drive.BaseURL;
const staticURL: string = window.Drive.StaticURL;
const recaptcha: string = window.Drive.ReCaptcha;
const recaptchaKey: string = window.Drive.ReCaptchaKey;
const signup: boolean = window.Drive.Signup;
const version: string = window.Drive.Version;
const logoURL = `${staticURL}/img/logo.svg?v=millitop-brand-1`;
const noAuth: boolean = window.Drive.NoAuth;
const authMethod = window.Drive.AuthMethod;
const logoutPage: string = window.Drive.LogoutPage;
const loginPage: boolean = window.Drive.LoginPage;
const theme: UserTheme = window.Drive.Theme;
const enableThumbs: boolean = window.Drive.EnableThumbs;
const resizePreview: boolean = window.Drive.ResizePreview;
const enableExec: boolean = window.Drive.EnableExec;
const tusSettings = window.Drive.TusSettings;
const origin = window.location.origin;
const tusEndpoint = `/api/tus`;
const hideLoginButton = window.Drive.HideLoginButton;

export interface SupabaseConfig {
  URL: string;
  Providers: string[];
  MagicLink: boolean;
  AllowLocal: boolean;
}

const supabase: SupabaseConfig | null = window.Drive.Supabase || null;

export {
  name,
  disableExternal,
  disableUsedPercentage,
  baseURL,
  logoURL,
  recaptcha,
  recaptchaKey,
  signup,
  version,
  noAuth,
  authMethod,
  logoutPage,
  loginPage,
  theme,
  enableThumbs,
  resizePreview,
  enableExec,
  tusSettings,
  origin,
  tusEndpoint,
  hideLoginButton,
  supabase,
};
