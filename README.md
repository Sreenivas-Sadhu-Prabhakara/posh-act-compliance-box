# PoSH Act Compliance Box

A compliance and record-keeping aid for the **Internal Committee** of a small Indian
employer under the **Sexual Harassment of Women at Workplace (Prevention, Prohibition
and Redressal) Act, 2013**.

One Go binary, standard library only, offline. Part of [Open MSME](https://sreenivas-sadhu-prabhakara.github.io/openmsme/) —
free tools for micro and small businesses.

**Explainer:** <https://sreenivas-sadhu-prabhakara.github.io/posh-act-compliance-box/>

> **It is not legal advice and it decides nothing.** Whether a complaint is made out,
> whether to extend a time limit, what action to recommend — the Act gives those
> decisions to the Internal Committee and to nobody else. This tool counts days,
> checks a composition against the Act's own list, and writes drafts for a person to
> read, fill in and sign.
>
> Every period and threshold is an editable parameter, labelled **check current rules**
> and shown with the provision it comes from. The Act and the Rules have been amended
> before. The tool states **no penalty amount at all**.

## What it does

**Checks whether the Internal Committee is properly constituted, on a date.** Every seat
in section 4(2), the women's share in section 4(4), and the three-year term cap in
section 4(3). A Member whose term has run out is reported as not seated and the
composition is recounted without them; terms ending within sixty days are warned about,
so the fresh order of nomination is written while there is still a Committee to write it.
It also warns when the Committee is exactly the size of the inquiry quorum, because one
absence then stops an inquiry.

It does not pretend to judgements it cannot make. Whether a post is "a senior level at
the workplace" within section 4(2)(a) is a judgement about your own organisation, and
the finding says so.

**Writes the three documents the employer has to be able to produce.** The written order
constituting the Committee (section 4(1)), a policy against sexual harassment built from
the Act's own structure, and the notice for display at a conspicuous place at the
workplace (section 19(b)). Plain text, periods filled in from your own parameters, a
`[square bracket]` wherever the employer has to decide something. Change a period in the
settings and the policy changes with it — the documents are generated, not templated.

**Keeps a case register that counts the clocks.** Seven statutory periods run on a
complaint and they start on different days. Each is shown with the day it runs from, the
day it is due, how many days are left, and — once the step is taken — whether it was in
time. A clock whose starting event has not happened reads *waiting*, not overdue. The
register leads with the overdue case and names the single next step.

**Reminds you to register the Committee on SHe-Box.** Several States and districts have
ordered private employers to register their Internal Committee on the SHe-Box portal,
[shebox.wcd.gov.in](https://shebox.wcd.gov.in): Jaipur (10 or more people, within 15 days
of the notice), Delhi (public notice of 12 June 2025), Karnataka (which cites the section 26
penalty), Noida and Odisha among them. It is not a duty in the Act and no national rule
was found ordering every employer to do it, so the tool records the date and reference of
your registration and, while they are blank at a headcount that needs a Committee, shows a
warning (not a gap) in the composition check, the order, the policy and the annual-report
notes: *check the notice for your place*. Files saved before 29 December 2026 have no
registration recorded and show the warning until you enter it.

**Compiles the annual report** to the employer and the District Officer (sections 21 and
22): complaints received, complaints disposed of, cases pending past the inquiry period at
the year end, workshops and awareness programmes carried out, and the nature of the action
the employer took — then cross-checks them. Cases carried in, plus received, less disposed
of, is what should be left open; when it is not, a closing date is missing, and the tool
says so before the report goes anywhere.

## Who it's for

Small Indian employers and the people who keep them compliant: **HR consultants** running
the function for several clients, **small-company admins** who are also the whole of HR,
and **Internal Committee members** — often an external NGO member who sits on several
Committees and needs each one's clock kept straight.

The threshold for a mandatory Internal Committee is ten workers, so this is a tool for the
ten-to-two-hundred band: too big to be outside the Act, too small to have a compliance
department. An employer below ten workers may constitute a Committee voluntarily and the
tool supports that, noting on the order that it is voluntary at that headcount. Section
4(1) requires a Committee at each office or administrative unit, so an employer with
branches runs one data file per unit.

## Confidentiality — who can read the data file

**The register holds case references and dates, not names.** There is no field in it for
the aggrieved woman, the respondent or a witness. Section 16 of the Act prohibits the
publication or making known of the contents of a complaint, the identity and addresses of
the aggrieved woman, the respondent and the witnesses, information relating to the
conciliation and inquiry proceedings, and the Committee's recommendations and the action
taken. Keeping the identities out of the file this tool writes means the file can be
opened to check a date, sit in a backup, or be shown to an auditor without breaching that
section. The Committee keeps the complaint, the statements and the names in its own sealed
custody. A test in this repository fails if anyone adds a field that would hold an
identity.

**Where it lives.** One JSON file on your own machine, at the path given to `-data`,
printed at startup and shown in the interface. It is written with owner-only permissions
(mode `0600`) and written atomically — to a temporary file in the same directory, then
renamed into place — so an interrupted write cannot corrupt what you had. Saving narrows
the permissions every time, in case the file arrived from a backup wider open than it
should be.

**Who can read it:** anyone who can log in as the account that runs the tool; anyone who
holds a backup or a copy of that file; anyone with physical access to an unencrypted disk
it sits on. Put it on an encrypted volume, keep it out of shared folders and sync
services, and treat a copy of it the way you would treat the Committee's paper file.

**The duty under section 16 is the employer's and the Committee's, not this tool's.** A
file mode is not a discharge of it. The tool makes confidentiality easier to keep; it
cannot keep it for you.

**Nothing leaves the machine.** The interface is embedded in the binary and served from
the loopback address. There is **no outbound network connection of any kind**: no account,
no telemetry, no analytics, no update check, no third-party script or font, no connection
to any government portal.

## The named rules it implements

Every figure below is editable in the tool and marked *check current rules*.

| What | Provision | Default |
|---|---|---|
| Workers at or above which an Internal Committee is mandatory | ss. 4 and 6 | 10 |
| Members from amongst employees, besides the Presiding Officer | s. 4(2)(b) | 2 |
| External Member — NGO, association, or familiar with these issues | s. 4(2)(c) | 1 |
| Share of the total Members nominated who must be women | s. 4(4) | one-half |
| Longest term of a Member from the date of nomination | s. 4(3) | 3 years |
| Period to make a complaint, from the incident or the last of a series | s. 9(1) | 3 months |
| Further period the Committee may allow, for reasons recorded in writing | proviso to s. 9(1) | 3 months |
| Copy of the complaint to the respondent | the Rules, 2013 | 7 working days |
| Respondent's reply, with documents and witnesses | the Rules, 2013 | 10 working days |
| Members present for the inquiry, including the Presiding Officer | the Rules, 2013 | 3 |
| **Inquiry to be completed** | **s. 11(4)** | **90 days** |
| Report to the employer after the inquiry is completed | s. 13(1) | 10 days |
| Employer to act on the recommendation | s. 13(4) | 60 days |
| Leave to the aggrieved woman while the inquiry is pending | s. 12(1) | up to 3 months |
| Appeal by either party | s. 18(2) | 90 days |
| Annual report to the employer and the District Officer | ss. 21 and 22 | each calendar year |
| Annual report due by | *no provision fixes a date* | 31 January — practice |
| Register the Internal Committee on SHe-Box (shebox.wcd.gov.in) | *not the Act*: orders of several States and districts — Jaipur, Delhi (12 June 2025), Karnataka, Noida, Odisha ([list](https://www.legal500.com/intelligence/india/employment-and-hr/mwcd-notification-on-she-box-portal), checked 22 December 2026) | a warning while no registration date is recorded; never blocks the check |

The generated policy and notice also state, without inventing figures: the prohibition
(s. 3(1)), the definition (s. 2(n)) and the circumstances (s. 3(2)); conciliation at the
aggrieved woman's request with no monetary settlement as its basis (s. 10); interim relief
while the inquiry is pending (s. 12); action on the report (s. 13); false or malicious
complaints, which a mere inability to substantiate does not attract (s. 14);
confidentiality (s. 16); the employer's duties (s. 19); and that a penalty exists under
s. 26 — with the figures left to the current text of that section.

## Install and run

Go 1.25 or later. No dependencies outside the standard library.

```sh
# build it once, then run the binary anywhere
go build -o posh-act-compliance-box .
./posh-act-compliance-box

# or run it straight from the source directory
go run .

# choose a different port, and put the register where it belongs
./posh-act-compliance-box -addr 127.0.0.1:8228 -data ~/Private/ic-register.json

# checks
gofmt -l .
go vet ./...
go test ./...
```

Then open <http://127.0.0.1:8080/>. It binds to the loopback address, so it is not
reachable from your network unless you deliberately change `-addr` — and for a
confidential register, do not.

Start under **Settings & the rules**: the employer's details, the district and the
District Officer, and the headcount. Then nominate the Committee under **Internal
Committee** and read the composition check. The documents fill themselves in from there.

## Scope and accuracy — what it does NOT do

- **It is not legal advice and it is not a decision-maker.** It does not decide whether a
  complaint is made out, whether to extend a time limit, what action to recommend, or
  whether a complaint is false or malicious. Those are the Committee's, and the Act gives
  them to nobody else.
- **It states no penalty amount.** Section 26 provides a penalty and a higher one on
  repetition; the tool sends you to the current text of the section. A test fails if any
  money figure reaches a generated document.
- **It cites no rule sub-clause numbers.** Three figures come from the Rules rather than
  the Act; the tool names *the Rules, 2013* and the period, and does not cite a number it
  would not vouch for.
- **The day the ninety days start is a reading.** Section 11(4) fixes the inquiry at
  ninety days without spelling out in terms which day they run from. This tool counts from
  the date the complaint was received, says so on the clock itself, and lets you change the
  period or the recorded date if your Committee counts differently.
- **The annual report's due date is practice, not law**, and the format is your District
  Officer's. The tool gathers and cross-checks the figures; it is the figures, not the form.
- **"Working days" is your week**, because the Rules do not define the term. The six-day
  default puts those deadlines earlier, never later.
- **It stores no conciliation or inquiry content** — no statements, no evidence, no
  reasoning. Only that a route was taken and on what date.
- **It ships no state variations** beyond the SHe-Box reminder. Several states have their
  own rules and notifications under the Act and some District Officers ask for more than
  the Act does. The tool does not know which SHe-Box notice, if any, covers your district,
  or its deadline. Every parameter is yours to change.
- **It knows only what you typed in.** A case you did not add cannot appear, a date typed
  wrongly stays wrong, and a composition check can only test the facts it was given.
- **It is not a filing service.** It submits nothing on anybody's behalf and is connected
  to no government system.

Confirm the current text of the Act and the Rules, your own State's rules, and your
District Officer's requirements before acting on anything here. Where a woman has been
harassed, the Act's remedies are not the only ones: several forms of sexual harassment are
also offences under criminal law, and nothing in the Act or in this tool takes away her
right to go to the police.

## Layout

```
main.go                     flags, embedded interface, loopback server
server.go                   stdlib net/http JSON API
store.go                    one local JSON file, atomic write, mode 0600
internal/posh/date.go       calendar dates, month clamping, working days
internal/posh/params.go     every editable period and threshold, with citations
internal/posh/committee.go  the section 4 composition check
internal/posh/case.go       a case, and the seven statutory clocks
internal/posh/register.go   the register, the board, the counts
internal/posh/annual.go     the annual report figures and their cross-checks
internal/posh/documents.go  the IC order, the policy, the notice, the report
web/                        the local interface
docs/                       the GitHub Pages explainer
```

## Licence

MIT. See [LICENSE](LICENSE).
