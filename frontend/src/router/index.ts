import type { RouteLocation } from "vue-router";
import { createRouter, createWebHistory } from "vue-router";
import Login from "@/views/Login.vue";
import Layout from "@/views/Layout.vue";
import Files from "@/views/Files.vue";
import Share from "@/views/Share.vue";
import Users from "@/views/settings/Users.vue";
import User from "@/views/settings/User.vue";
import Settings from "@/views/Settings.vue";
import GlobalSettings from "@/views/settings/Global.vue";
import ProfileSettings from "@/views/settings/Profile.vue";
import Shares from "@/views/settings/Shares.vue";
import Errors from "@/views/Errors.vue";
import Recent from "@/views/Recent.vue";
import Starred from "@/views/Starred.vue";
import SharedLinks from "@/views/Shared.vue";
import Projects from "@/views/Projects.vue";
import Meetings from "@/views/Meetings.vue";
import MeetGuest from "@/views/MeetGuest.vue";
import Calendar from "@/views/Calendar.vue";
import Study from "@/views/Study.vue";
import Meeting from "@/views/Meeting.vue";
import Project from "@/views/Project.vue";
import Mavae from "@/views/Mavae.vue";
import { useAuthStore } from "@/stores/auth";
import { baseURL, name } from "@/utils/constants";
import i18n from "@/i18n";
import { recaptcha, loginPage } from "@/utils/constants";
import { login, validateLogin } from "@/utils/auth";

const titles = {
  Login: "sidebar.login",
  Share: "buttons.share",
  Files: "files.files",
  Recent: "drive.recent",
  Starred: "drive.starred",
  SharedLinks: "drive.sharedLinks",
  Projects: "projects.title",
  Project: "projects.title",
  Meetings: "meetings.title",
  Study: "study.title",
  Meeting: "meetings.title",
  Mavae: "mavae.title",
  Settings: "sidebar.settings",
  ProfileSettings: "settings.profileSettings",
  Shares: "settings.shareManagement",
  GlobalSettings: "settings.globalSettings",
  Users: "settings.users",
  User: "settings.user",
  Forbidden: "errors.forbidden",
  NotFound: "errors.notFound",
  InternalServerError: "errors.internal",
};

const routes = [
  {
    path: "/desktop",
    component: Layout,
    meta: { requiresAuth: true },
    children: [
      {
        path: "",
        name: "DesktopDownload",
        component: () => import("@/views/DesktopDownload.vue"),
      },
    ],
  },
  {
    path: "/login",
    name: "Login",
    component: Login,
  },
  {
    path: "/share",
    component: Layout,
    children: [
      {
        path: ":path*",
        name: "Share",
        component: Share,
      },
    ],
  },
  {
    path: "/files",
    component: Layout,
    meta: {
      requiresAuth: true,
    },
    children: [
      {
        path: ":path*",
        name: "Files",
        component: Files,
      },
    ],
  },
  {
    path: "/recent",
    component: Layout,
    meta: {
      requiresAuth: true,
    },
    children: [
      {
        path: "",
        name: "Recent",
        component: Recent,
      },
    ],
  },
  {
    path: "/starred",
    component: Layout,
    meta: {
      requiresAuth: true,
    },
    children: [
      {
        path: "",
        name: "Starred",
        component: Starred,
      },
    ],
  },
  {
    path: "/shared",
    component: Layout,
    meta: {
      requiresAuth: true,
    },
    children: [
      {
        path: "",
        name: "SharedLinks",
        component: SharedLinks,
      },
    ],
  },
  {
    path: "/study",
    component: Layout,
    meta: {
      requiresAuth: true,
    },
    children: [
      {
        path: "",
        name: "Study",
        component: Study,
      },
    ],
  },
  {
    path: "/calendar",
    name: "Calendar",
    component: Calendar,
    meta: { requiresAuth: true },
  },
  {
    // Public: a guest opens an invite link with no Drive account.
    path: "/meet/:token",
    name: "MeetGuest",
    component: MeetGuest,
  },
  {
    path: "/meetings",
    component: Layout,
    meta: {
      requiresAuth: true,
    },
    children: [
      {
        path: "",
        name: "Meetings",
        component: Meetings,
      },
      {
        path: ":id",
        name: "Meeting",
        component: Meeting,
      },
    ],
  },
  {
    path: "/projects",
    component: Layout,
    meta: {
      requiresAuth: true,
    },
    children: [
      {
        path: "",
        name: "Projects",
        component: Projects,
      },
      {
        path: ":id",
        name: "Project",
        component: Project,
      },
    ],
  },
  {
    path: "/mavae",
    component: Layout,
    meta: {
      requiresAuth: true,
    },
    children: [
      {
        path: "",
        name: "Mavae",
        component: Mavae,
      },
    ],
  },
  {
    path: "/settings",
    component: Layout,
    meta: {
      requiresAuth: true,
    },
    children: [
      {
        path: "",
        name: "Settings",
        component: Settings,
        redirect: {
          path: "/settings/profile",
        },
        children: [
          {
            path: "devices",
            name: "SyncDevices",
            component: () => import("@/views/settings/Devices.vue"),
          },
          {
            path: "connect-apps",
            name: "ConnectApps",
            component: () => import("@/views/settings/ConnectApps.vue"),
          },
          {
            path: "connect-desktop",
            name: "DesktopConnect",
            component: () => import("@/views/settings/ConnectDesktop.vue"),
          },
          {
            path: "backups",
            name: "BackupAdmin",
            component: () => import("@/views/settings/Backups.vue"),
            meta: { requiresAdmin: true },
          },
          {
            path: "backup-automation",
            name: "BackupAutomation",
            component: () => import("@/views/settings/BackupAutomation.vue"),
            meta: { requiresAdmin: true },
          },
          {
            path: "profile",
            name: "ProfileSettings",
            component: ProfileSettings,
          },
          {
            path: "shares",
            name: "Shares",
            component: Shares,
          },
          {
            path: "global",
            name: "GlobalSettings",
            component: GlobalSettings,
            meta: {
              requiresAdmin: true,
            },
          },
          {
            path: "users",
            name: "Users",
            component: Users,
            meta: {
              requiresAdmin: true,
            },
          },
          {
            path: "users/:id",
            name: "User",
            component: User,
            meta: {
              requiresAdmin: true,
            },
          },
        ],
      },
    ],
  },
  {
    path: "/403",
    name: "Forbidden",
    component: Errors,
    props: {
      errorCode: 403,
      showHeader: true,
    },
  },
  {
    path: "/404",
    name: "NotFound",
    component: Errors,
    props: {
      errorCode: 404,
      showHeader: true,
    },
  },
  {
    path: "/500",
    name: "InternalServerError",
    component: Errors,
    props: {
      errorCode: 500,
      showHeader: true,
    },
  },
  {
    path: "/:catchAll(.*)*",
    redirect: (to: RouteLocation) => {
      const catchAll = to.params.catchAll;
      if (!catchAll) return "/files/";
      return `/files/${Array.isArray(catchAll) ? catchAll.join("/") : catchAll}`;
    },
  },
];

async function initAuth() {
  if (loginPage) {
    await validateLogin();
  } else {
    await login("", "", "");
  }

  if (recaptcha) {
    await new Promise<void>((resolve) => {
      const check = () => {
        if (typeof window.grecaptcha === "undefined") {
          setTimeout(check, 100);
        } else {
          resolve();
        }
      };

      check();
    });
  }
}

const router = createRouter({
  history: createWebHistory(baseURL),
  routes,
});

router.beforeResolve(async (to, from) => {
  const title =
    to.name === "BackupAutomation"
      ? "Backup scheduling"
      : to.name === "BackupAdmin"
        ? "Backup administration"
        : to.name === "DesktopDownload"
          ? "Drive Desktop"
          : to.name === "DesktopConnect"
            ? "Connect Drive Desktop"
            : to.name === "SyncDevices"
              ? "Desktop sync"
              : to.name === "ConnectApps"
                ? "Connect apps"
                : i18n.global.t(titles[to.name as keyof typeof titles]);
  document.title = title + " - " + name;

  const authStore = useAuthStore();

  // this will only be null on first route
  if (from.name == null) {
    try {
      await initAuth();
    } catch (error) {
      console.error(error);
    }
  }

  if (to.path.endsWith("/login") && authStore.isLoggedIn) {
    return { path: "/files/" };
  }

  if (to.matched.some((record) => record.meta.requiresAuth)) {
    if (!authStore.isLoggedIn) {
      return {
        path: "/login",
        query: { redirect: to.fullPath },
      };
    }

    if (to.matched.some((record) => record.meta.requiresAdmin)) {
      if (authStore.user === null || !authStore.user.perm.admin) {
        return { path: "/403" };
      }
    }
  }

  return;
});

export { router, router as default };
