// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.runSessionWithIngress.func9.1
// address: 0x71d540
// body: available
// range: 0x71d540-0x71d5c4 inclusive
// range: 0x71d5d0-0x71d5d9 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a64830 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/session.go:293
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.runSessionWithIngress.func9.1()
   ??? */

void pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_runSessionWithIngress_func9_1(void)

{
  runtime_hchan *c;
  int unaff_RDX;
  undefined1 uStack0000000000000000;
  code *local_30;
  undefined8 local_28;
  undefined1 local_20 [16];
  code **local_10;
  
  while (&uStack0000000000000000 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack();
  }
  local_28 = *(undefined8 *)(unaff_RDX + 8);
  c = *(runtime_hchan **)(unaff_RDX + 0x18);
  local_30 = pxcloud_next_internal_tunnel_runSessionWithIngress_func9_1_deferwrap1;
  local_10 = &local_30;
  local_20 = (*(code *)**(undefined8 **)(unaff_RDX + 0x10))();
  runtime::runtime_selectnbsend(c,local_20);
  (**local_10)();
  return;
}

