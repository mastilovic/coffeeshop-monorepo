import { ChangeDetectionStrategy, Component } from '@angular/core';
import { RouterLink } from '@angular/router';

@Component({
  selector: 'app-terms-of-service',
  standalone: true,
  imports: [RouterLink],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <div class="terms-page">
      <article class="terms-doc">
        <p class="terms-kicker">Draft</p>
        <h1 class="terms-title">Terms of Service</h1>
        <p class="terms-meta">Last updated: December 15, 2026</p>

        <p>
          These draft terms describe the rules for using <strong>Find</strong> (“Find”, “we”,
          “us”) — the Find web app and phone app. They are product documentation for
          transparency and store listings; they are not final legal counsel and may be
          updated as the product evolves.
        </p>

        <h2>Who we are</h2>
        <p>
          Find helps people discover cafes and events, make reservations, collect loyalty
          stamps and offers, and—for shop owners—manage shops, teams, and billing. The
          service is operated under the Find product hosted at app.kafenerija.online.
        </p>

        <h2>Accounts and acceptable use</h2>
        <p>
          You are responsible for keeping your <strong>account</strong> credentials secure
          and for activity under your account. You agree to use Find lawfully and not to
          abuse the service (for example by attempting unauthorized access, harassing other
          users, or misusing shop or reservation features). We may suspend or close accounts
          that violate these expectations.
        </p>

        <h2>Reservations</h2>
        <p>
          When you request or manage a <strong>reservation</strong>, you agree to provide
          accurate party size and timing details and to honor or cancel according to the
          shop’s practices as shown in Find. Shops remain responsible for fulfilling
          reservation requests they accept.
        </p>

        <h2>Billing and subscriptions</h2>
        <p>
          Shop owners who choose a paid plan agree to the <strong>billing</strong> and
          <strong>subscription</strong> terms shown at purchase. Fees, plan features, and
          renewal or cancellation options are presented in the billing screens. Payment
          processing, if any, is handled by the payment provider configured for Find.
        </p>

        <h2>Loyalty stamps and offers</h2>
        <p>
          Loyalty <strong>stamps</strong> and related <strong>offers</strong> (for example
          rewards after a stamp threshold, birthday or campaign messages) are provided by
          participating shops through Find. Stamp balances, rewards, and promotional offers
          may change when a shop updates its program; Find does not guarantee a specific
          reward beyond what the shop configures in the product.
        </p>

        <h2>Service availability</h2>
        <p>
          We aim to keep Find available and reliable, but we do not warrant uninterrupted
          access. Features may change as the product evolves.
        </p>

        <h2>Contact</h2>
        <p>
          Questions about these terms can be sent to
          <a href="mailto:legal@kafenerija.online">legal&#64;kafenerija.online</a>
          until a permanent contact channel is published.
        </p>

        <h2>Updates</h2>
        <p>
          We may revise this draft as Find’s features or hosting change. The “Last updated”
          date at the top will change when we publish a new version at this URL.
        </p>

        <p class="terms-footer">
          <a routerLink="/login">Back to sign in</a>
        </p>
      </article>
    </div>
  `,
  styles: `
    .terms-page {
      min-height: 100vh;
      background: #121212;
      padding: 2rem 1rem 3rem;
    }
    .terms-doc {
      max-width: 40rem;
      margin: 0 auto;
      color: #e8e8e8;
      line-height: 1.6;
    }
    .terms-kicker {
      color: #d4a574;
      font-size: 0.75rem;
      letter-spacing: 0.08em;
      text-transform: uppercase;
      margin: 0 0 0.5rem;
    }
    .terms-title {
      color: #fff;
      font-size: 1.75rem;
      margin: 0 0 0.25rem;
    }
    .terms-meta {
      color: #888;
      font-size: 0.875rem;
      margin: 0 0 1.5rem;
    }
    h2 {
      color: #fff;
      font-size: 1.125rem;
      margin: 1.75rem 0 0.5rem;
    }
    p {
      margin: 0 0 0.75rem;
    }
    a {
      color: #d4a574;
    }
    .terms-footer {
      margin-top: 2rem;
      padding-top: 1rem;
      border-top: 1px solid #2a2a3e;
    }
  `,
})
export class TermsOfServiceComponent {}
