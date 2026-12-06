"use client";

import * as React from "react";

import { toast } from "sonner";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Label } from "@/components/ui/label";
import { Badge } from "@/components/ui/badge";
import { t } from "@/i18n";
import { apiFetch } from "@/lib/api-fetch";

interface User {
  id: number;
  username: string;
  display_name: string;
  email: string | null;
  source: string;
  role: string;
  is_break_glass: boolean;
  created_at: string;
  last_login_at: string | null;
  disabled_at: string | null;
}

const ROLE_COLORS: Record<string, string> = {
  admin: "bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200",
  operator: "bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-200",
  viewer: "bg-gray-100 text-gray-800 dark:bg-gray-700 dark:text-gray-200",
  auditor: "bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200",
};

export default function UsersPage() {
  const [users, setUsers] = React.useState<User[]>([]);
  const [loading, setLoading] = React.useState(true);
  const [modalOpen, setModalOpen] = React.useState(false);
  const [form, setForm] = React.useState({
    username: "",
    display_name: "",
    password: "",
    role: "operator",
  });
  const [submitting, setSubmitting] = React.useState(false);

  const load = React.useCallback(async () => {
    setLoading(true);
    try {
      const res = await apiFetch("/api/users");
      const body = await res.json();
      if (body.users) setUsers(body.users);
    } catch {
      toast.error(t("Failed to load users"));
    } finally {
      setLoading(false);
    }
  }, []);

  React.useEffect(() => { load(); }, [load]);

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!form.username || !form.password) return;
    setSubmitting(true);
    try {
      const res = await apiFetch("/api/users", {
        method: "POST",
        body: JSON.stringify(form),
      });
      if (!res.ok) {
        const err = await res.json();
        toast.error(err.error || t("Failed to create user"));
        return;
      }
      toast.success(t("User created"));
      setModalOpen(false);
      setForm({ username: "", display_name: "", password: "", role: "operator" });
      load();
    } catch {
      toast.error(t("Failed to create user"));
    } finally {
      setSubmitting(false);
    }
  };

  const handleDisable = async (id: number) => {
    if (!confirm(t("Disable this user? They will not be able to sign in."))) return;
    try {
      const res = await apiFetch(`/api/users/${id}`, {
        method: "PATCH",
        body: JSON.stringify({ disabled: true }),
      });
      if (!res.ok) {
        const err = await res.json();
        toast.error(err.error || t("Failed to disable user"));
        return;
      }
      toast.success(t("User disabled"));
      load();
    } catch {
      toast.error(t("Failed to disable user"));
    }
  };

  const handleRoleChange = async (id: number, role: string) => {
    try {
      const res = await apiFetch(`/api/users/${id}`, {
        method: "PATCH",
        body: JSON.stringify({ role }),
      });
      if (!res.ok) {
        const err = await res.json();
        toast.error(err.error || t("Failed to update role"));
        return;
      }
      toast.success(t("Role updated"));
      load();
    } catch {
      toast.error(t("Failed to update role"));
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold">{t("Users")}</h1>
          <p className="text-muted-foreground text-sm">
            {t("Manage user accounts and roles")}
          </p>
        </div>
        <Button onClick={() => setModalOpen(true)}>{t("Add User")}</Button>
      </div>

      {loading ? (
        <p className="text-muted-foreground">{t("Loading...")}</p>
      ) : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>{t("Username")}</TableHead>
              <TableHead>{t("Display Name")}</TableHead>
              <TableHead>{t("Role")}</TableHead>
              <TableHead>{t("Source")}</TableHead>
              <TableHead>{t("Last Login")}</TableHead>
              <TableHead className="w-24" />
            </TableRow>
          </TableHeader>
          <TableBody>
            {users.length === 0 && (
              <TableRow>
                <TableCell colSpan={6} className="text-center text-muted-foreground">
                  {t("No users found")}
                </TableCell>
              </TableRow>
            )}
            {users.map((u) => (
              <TableRow key={u.id}>
                <TableCell className="font-medium">
                  {u.username}
                  {u.is_break_glass && (
                    <Badge variant="outline" className="ml-2 text-xs">
                      {t("break-glass")}
                    </Badge>
                  )}
                </TableCell>
                <TableCell>{u.display_name || u.username}</TableCell>
                <TableCell>
                  <Select
                    value={u.role || "operator"}
                    onValueChange={(v) => handleRoleChange(u.id, v)}
                  >
                    <SelectTrigger className="h-7 w-28 text-xs">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="admin">{t("Admin")}</SelectItem>
                      <SelectItem value="operator">{t("Operator")}</SelectItem>
                      <SelectItem value="viewer">{t("Viewer")}</SelectItem>
                      <SelectItem value="auditor">{t("Auditor")}</SelectItem>
                    </SelectContent>
                  </Select>
                </TableCell>
                <TableCell className="text-muted-foreground text-sm">
                  {u.source}
                </TableCell>
                <TableCell className="text-muted-foreground text-sm">
                  {u.last_login_at
                    ? new Date(u.last_login_at).toLocaleString()
                    : t("Never")}
                </TableCell>
                <TableCell>
                  <Button
                    variant="ghost"
                    size="sm"
                    className="text-destructive hover:text-destructive"
                    onClick={() => handleDisable(u.id)}
                  >
                    {t("Disable")}
                  </Button>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}

      {/* Create User Dialog */}
      <Dialog open={modalOpen} onOpenChange={setModalOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{t("Add User")}</DialogTitle>
            <DialogDescription>
              {t("Create a new user account with a local password.")}
            </DialogDescription>
          </DialogHeader>
          <form onSubmit={handleCreate} className="space-y-4">
            <div>
              <Label htmlFor="username">{t("Username")}</Label>
              <Input
                id="username"
                value={form.username}
                onChange={(e) => setForm({ ...form, username: e.target.value })}
                required
                autoFocus
              />
            </div>
            <div>
              <Label htmlFor="display_name">{t("Display Name")}</Label>
              <Input
                id="display_name"
                value={form.display_name}
                onChange={(e) => setForm({ ...form, display_name: e.target.value })}
              />
            </div>
            <div>
              <Label htmlFor="password">{t("Password")}</Label>
              <Input
                id="password"
                type="password"
                value={form.password}
                onChange={(e) => setForm({ ...form, password: e.target.value })}
                required
                minLength={12}
              />
            </div>
            <div>
              <Label>{t("Role")}</Label>
              <Select
                value={form.role}
                onValueChange={(v) => setForm({ ...form, role: v })}
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="admin">{t("Admin")}</SelectItem>
                  <SelectItem value="operator">{t("Operator")}</SelectItem>
                  <SelectItem value="viewer">{t("Viewer")}</SelectItem>
                  <SelectItem value="auditor">{t("Auditor")}</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                onClick={() => setModalOpen(false)}
              >
                {t("Cancel")}
              </Button>
              <Button type="submit" disabled={submitting}>
                {submitting ? t("Creating...") : t("Create")}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
    </div>
  );
}
