"use client";

import * as React from "react";

import { toast } from "sonner";
import { CheckCircle, ShieldCheck, AlertTriangle, Clock } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Badge } from "@/components/ui/badge";
import { t } from "@/i18n";
import { api } from "@/lib/api";
import { apiFetch } from "@/lib/api-fetch";

interface LicenseInfo {
  tier: string;
  status: string;
  expires_at?: string;
  max_users: number;
  max_tasks: number;
  days_left: number;
}

interface CompanyEntry {
  id: number;
  name: string;
  role: string;
}

export default function LicensePage() {
  const [companies, setCompanies] = React.useState<CompanyEntry[]>([]);
  const [selectedCompany, setSelectedCompany] = React.useState<number>(0);
  const [licenseKey, setLicenseKey] = React.useState("");
  const [licenseInfo, setLicenseInfo] = React.useState<LicenseInfo | null>(null);
  const [loading, setLoading] = React.useState(false);
  const [activating, setActivating] = React.useState(false);

  // Load companies the user is an owner of.
  React.useEffect(() => {
    apiFetch("/api/company-members")
      .then((r) => r.json())
      .then((data) => {
        const owned = (data.companies || []).filter(
          (c: CompanyEntry) => c.role === "owner" || c.role === "admin",
        );
        setCompanies(owned);
        if (owned.length > 0) setSelectedCompany(owned[0].id);
      })
      .catch(() => toast.error(t("Failed to load companies")));
  }, []);

  // Load license status for selected company.
  React.useEffect(() => {
    if (!selectedCompany) return;
    setLoading(true);
    apiFetch(`/api/license/status?company=${selectedCompany}`)
      .then((r) => r.json())
      .then((data) => {
        setLicenseInfo(data.licensed ? data.license : null);
      })
      .catch(() => setLicenseInfo(null))
      .finally(() => setLoading(false));
  }, [selectedCompany]);

  const handleActivate = async () => {
    if (!licenseKey || !selectedCompany) return;
    setActivating(true);
    try {
      const res = await apiFetch("/api/license/activate", {
        method: "POST",
        body: JSON.stringify({
          license_key: licenseKey,
          company_id: selectedCompany,
        }),
      });
      if (!res.ok) {
        const err = await res.json();
        toast.error(err.error || t("Activation failed"));
        return;
      }
      toast.success(t("License activated successfully"));
      setLicenseKey("");
      // Reload license info.
      const statusRes = await apiFetch(`/api/license/status?company=${selectedCompany}`);
      const data = await statusRes.json();
      setLicenseInfo(data.licensed ? data.license : null);
    } catch {
      toast.error(t("Activation failed"));
    } finally {
      setActivating(false);
    }
  };

  const tierBadge = (tier: string) => {
    const colors: Record<string, string> = {
      trial: "bg-yellow-100 text-yellow-800",
      standard: "bg-blue-100 text-blue-800",
      professional: "bg-purple-100 text-purple-800",
      enterprise: "bg-green-100 text-green-800",
    };
    return colors[tier] || "bg-gray-100 text-gray-800";
  };

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold">{t("License Management")}</h1>
        <p className="text-muted-foreground text-sm">
          {t("Activate and manage your license keys")}
        </p>
      </div>

      {/* Company selector */}
      {companies.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle>{t("Select Company")}</CardTitle>
            <CardDescription>
              {t("Choose which company to activate the license for")}
            </CardDescription>
          </CardHeader>
          <CardContent>
            <Select
              value={String(selectedCompany)}
              onValueChange={(v) => setSelectedCompany(Number(v))}
            >
              <SelectTrigger>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {companies.map((c) => (
                  <SelectItem key={c.id} value={String(c.id)}>
                    {c.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </CardContent>
        </Card>
      )}

      {/* License Status */}
      {selectedCompany > 0 && (
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <ShieldCheck className="size-5" />
              {t("License Status")}
            </CardTitle>
          </CardHeader>
          <CardContent>
            {loading ? (
              <p className="text-muted-foreground">{t("Loading...")}</p>
            ) : licenseInfo ? (
              <div className="space-y-4">
                <div className="flex items-center gap-2">
                  <Badge className={tierBadge(licenseInfo.tier)}>
                    {licenseInfo.tier.toUpperCase()}
                  </Badge>
                  <Badge
                    variant={licenseInfo.status === "active" ? "default" : "destructive"}
                  >
                    {licenseInfo.status}
                  </Badge>
                </div>
                <div className="grid grid-cols-2 gap-4 text-sm">
                  <div>
                    <span className="text-muted-foreground">{t("Max Users")}: </span>
                    <span className="font-medium">
                      {licenseInfo.max_users > 0 ? licenseInfo.max_users : t("Unlimited")}
                    </span>
                  </div>
                  <div>
                    <span className="text-muted-foreground">{t("Max Tasks")}: </span>
                    <span className="font-medium">
                      {licenseInfo.max_tasks > 0 ? licenseInfo.max_tasks : t("Unlimited")}
                    </span>
                  </div>
                  {licenseInfo.expires_at && (
                    <div className="col-span-2">
                      <span className="text-muted-foreground">{t("Expires")}: </span>
                      <span className="font-medium">
                        {new Date(licenseInfo.expires_at).toLocaleDateString()}
                      </span>
                      {licenseInfo.days_left <= 30 && (
                        <Badge variant="destructive" className="ml-2">
                          <AlertTriangle className="size-3 mr-1" />
                          {licenseInfo.days_left} {t("days left")}
                        </Badge>
                      )}
                    </div>
                  )}
                </div>
              </div>
            ) : (
              <div className="flex items-center gap-2 text-muted-foreground">
                <Clock className="size-4" />
                {t("No active license. Activate one below.")}
              </div>
            )}
          </CardContent>
        </Card>
      )}

      {/* Activation */}
      {selectedCompany > 0 && !licenseInfo && (
        <Card>
          <CardHeader>
            <CardTitle>{t("Activate License")}</CardTitle>
            <CardDescription>
              {t("Enter the license key you received from ALBTIK CYBERSECURITY")}
            </CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-2">
              <Label htmlFor="license-key">{t("License Key")}</Label>
              <Input
                id="license-key"
                placeholder="ALBTIK-XXXX-XXXX-XXXX"
                value={licenseKey}
                onChange={(e) => setLicenseKey(e.target.value.toUpperCase())}
                className="font-mono"
              />
            </div>
          </CardContent>
          <CardFooter>
            <Button
              onClick={handleActivate}
              disabled={activating || !licenseKey}
            >
              <CheckCircle className="size-4 mr-2" />
              {activating ? t("Activating...") : t("Activate")}
            </Button>
          </CardFooter>
        </Card>
      )}
    </div>
  );
}
