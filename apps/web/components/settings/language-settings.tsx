"use client";
import { useTranslation } from "react-i18next";
import { IconLanguage } from "@tabler/icons-react";
import { Label } from "@kandev/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@kandev/ui/select";
import { SettingsSection } from "@/components/settings/settings-section";
import { CardContent } from "@kandev/ui/card";
import { SettingsCard } from "@/components/settings/settings-card";
import { readBootPayload } from "@/src/boot-payload";
import { pseudoLocaleAvailable } from "@/lib/i18n/boot";
import { toast } from "@/lib/toast/sonner";
import { useChooseLocale } from "@/hooks/domains/settings/use-saved-locale";
import { LOCALE_LABELS, normalizeLocale, selectableLocales } from "@/lib/i18n";
import { GENERAL_SETTINGS_TARGETS } from "@/lib/settings-discovery/catalog/preferences";

/**
 * Language switcher. Applies and saves immediately, so this surface owns no
 * unsaved state and does not register a save contributor.
 * The pseudo QA locale is hidden in production builds.
 */
export function LanguageSettings() {
  const { t, i18n } = useTranslation();
  const chooseLocale = useChooseLocale();

  // Not `import.meta.env.PROD`: the e2e harness serves a production bundle, so
  // that constant would hide the pseudo locale the QA specs rely on.
  const options = selectableLocales(!pseudoLocaleAvailable(readBootPayload()));

  const handleChange = (value: string) => {
    chooseLocale(normalizeLocale(value)).catch(() => toast.error(t("settings:languageSaveFailed")));
  };

  return (
    <SettingsSection
      icon={<IconLanguage className="h-5 w-5" />}
      title={t("settings:language")}
      description={t("settings:chooseTheLanguageUsedAcrossThe")}
    >
      <SettingsCard discoveryTargetId={GENERAL_SETTINGS_TARGETS.displayLanguage}>
        {/* Card only supplies vertical padding; the horizontal px-4 comes from
            CardContent, which every other settings card here goes through. */}
        <CardContent>
          <div className="flex flex-col gap-2">
            <Label htmlFor="language-select">{t("settings:displayLanguage")}</Label>
            <Select value={normalizeLocale(i18n.language)} onValueChange={handleChange}>
              <SelectTrigger
                id="language-select"
                className="w-64"
                aria-label={t("settings:displayLanguage")}
              >
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {options.map((candidate) => (
                  <SelectItem key={candidate} value={candidate}>
                    {LOCALE_LABELS[candidate]}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <p className="text-sm text-muted-foreground">
              {t("settings:changesTheLanguageOfTheKandev")}
            </p>
          </div>
        </CardContent>
      </SettingsCard>
    </SettingsSection>
  );
}
