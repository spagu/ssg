// What GET /api/campaigns adds to each row of a page (#469): the campaign's
// clicks and its attributed hard bounces and complaints, so the list can show
// them beside the sent count, with rates. Two statements for the whole page,
// each over a primary key (click_links, campaign_bounces) — never one stats
// call per row. Unsubscribes are not here: their attribution reads every send
// of a campaign (stats-headline.ts), too much for a list read on every visit;
// the Overview and the campaign's own page show them.

import { clickTotals } from "./stats-headline";
import { campaignsBounces } from "./stats-bounces";
import type { BounceCounts } from "./stats-bounces";
import type { Env } from "./lib";

export interface ListFigures {
  clicks: number;
  hardBounces: number | null; // null: the transport reports nothing that names a campaign
  complaints: number | null;
}

export async function listFigures(env: Env, ids: string[]): Promise<Map<string, ListFigures>> {
  const clicks = await clickTotals(env, ids);
  const bounces = await campaignsBounces(env, ids);
  return new Map(
    ids.map((id) => {
      const b = bounces.get(id) as BounceCounts; // campaignsBounces answers every id
      return [id, { clicks: clicks.get(id) ?? 0, hardBounces: b.hard, complaints: b.complaints }];
    }),
  );
}
