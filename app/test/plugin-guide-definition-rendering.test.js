const path = require('path');

const { LOCALES, buildGuides } = require('../../scripts/plugin-tutorial-source');
const {
  buildLocales,
  guideLocaleBundle,
  renderGuideDocument
} = require('../../scripts/build-plugin-docs');

describe('plugin guide definition rendering', () => {
  const repoRoot = path.join(__dirname, '..', '..');

  // The test renders in memory. Running the build script itself would rewrite
  // the tracked pages, locale bundles, and sitemap of the real repository.
  function renderAll() {
    const guides = buildGuides(repoRoot);
    const values = buildLocales(guides);
    const byId = new Map(guides.map((guide) => [guide.id, guide]));
    return {
      guides,
      pages: new Map(guides.map((guide) => [guide.id, renderGuideDocument(guide, values, byId)])),
      bundles: Object.fromEntries(LOCALES.map((locale) => [locale, guideLocaleBundle(values[locale])]))
    };
  }

  test('renders each GuideDefinition section and its localized bundle entries', () => {
    const { guides, pages, bundles } = renderAll();

    for (const guide of guides) {
      const page = pages.get(guide.id);
      for (const section of ['purpose', 'activation', 'workflows', 'settings', 'integrations', 'controls', 'troubleshooting']) {
        expect(page).toContain(`data-guide-section="${section}"`);
      }

      for (const locale of LOCALES) {
        const values = bundles[locale];
        expect(Object.values(values).some((value) => typeof value === 'string' && value.includes('${'))).toBe(false);
        expect(values[`docs.plugin.${guide.id}.purpose`]).toEqual(expect.any(String));
        expect(values[`docs.plugin.${guide.id}.activation.navigation`]).toEqual(expect.any(String));
        expect(values[`docs.plugin.${guide.id}.workflows.golden-path.title`]).toEqual(expect.any(String));
        expect(values[`docs.plugin.${guide.id}.settings.0.purpose`]).toEqual(expect.any(String));
        expect(values[`docs.plugin.${guide.id}.integrations.0.description`]).toEqual(expect.any(String));
        expect(values[`docs.plugin.${guide.id}.troubleshooting.0.resolution`]).toEqual(expect.any(String));
      }
    }
  });

  test('derives plugin integrations from the shipped implementation rather than guide mode labels', () => {
    const guides = buildGuides(repoRoot);
    const emojiRain = guides.find((guide) => guide.id === 'emoji-rain');

    expect(guides.every((guide) => guide.definition.integrations.some((integration) => integration.type === 'local-surface'))).toBe(true);
    expect(emojiRain.definition.integrations).toEqual(expect.arrayContaining([
      expect.objectContaining({ type: 'rest', value: '/api/emoji-rain/config' }),
      expect.objectContaining({ type: 'flow-action', value: 'emoji_rain_trigger' })
    ]));
  });

  test('localizes a controls mapping that falls back to the settings guide section', () => {
    const mappingKey = 'docs.plugin.advanced-timer.controls.6.mapping';
    const expectedByLocale = {
      de: 'Referenz der Workflow-Steuerelemente',
      en: 'Workflow control reference',
      es: 'Referencia de controles del flujo',
      fr: 'Référence des contrôles du flux'
    };

    const { bundles } = renderAll();
    for (const locale of LOCALES) {
      expect(bundles[locale][mappingKey]).toBe(expectedByLocale[locale]);
      expect(bundles[locale][mappingKey]).not.toBe('guide-settings');
    }
  });
});
