// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.nextPacedSend
// address: 0x716240
// body: available
// range: 0x716240-0x7163c4 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a63c40 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/pacing.go:8
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.nextPacedSend(struct? {8, 8, 8},
   struct? {8, 8, 8}, 8, 8) ??? */

void pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_nextPacedSend
               (int param_1,int param_2,time_Location *param_3,int param_4,int param_5,
               time_Location *param_6,undefined8 param_7,undefined8 param_8)

{
  char cVar1;
  int extraout_RAX;
  time_Time self;
  time_Time self_00;
  time_Time self_01;
  undefined1 uStack0000000000000000;
  time_Location *ptStack0000000000000018;
  time_Location *ptStack0000000000000030;
  undefined8 uStack0000000000000038;
  undefined8 uStack0000000000000040;
  
  ptStack0000000000000018 = param_3;
  ptStack0000000000000030 = param_6;
  uStack0000000000000038 = param_7;
  uStack0000000000000040 = param_8;
  while (&uStack0000000000000000 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  self_01.loc = ptStack0000000000000030;
  if ((param_4 == 0) && (param_5 == 0)) {
    param_4 = param_1;
    self_01.loc = ptStack0000000000000018;
    param_5 = param_2;
  }
  self.ext = param_2;
  self.wall = param_1;
  self.loc = ptStack0000000000000018;
  time::time_Time_Add(self);
  self_00.ext = param_5;
  self_00.wall = param_4;
  self_00.loc = self_01.loc;
  cVar1 = time::time_Time_Before(self_00);
  if (cVar1 != '\0') {
    self_01.loc = self.loc;
    param_4 = extraout_RAX;
    param_5 = self.ext;
  }
  self_01.ext = param_5;
  self_01.wall = param_4;
  self_01.loc = self_01.loc;
  time::time_Time_Add(self_01);
  return;
}

