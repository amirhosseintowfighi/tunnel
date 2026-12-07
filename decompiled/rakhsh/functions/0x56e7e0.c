// rea decompile_all
// name: pxcloud-next/internal/entitlement::pxcloud-next/internal/entitlement.Guard
// address: 0x56e7e0
// body: available
// range: 0x56e7e0-0x56e906 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x0056e853) */
/* Golang function info: {@address 00a2a600 "Flags: []"}
   Golang source: pxcloud-next/internal/entitlement/entitlement.go:259
   Golang stacktrace signature: func pxcloud-next/internal/entitlement.Guard(struct? {8, 8}, struct?
   {8, 8}, struct? {8, 8}, struct? {8, 8}) ??? */

void pxcloud-next/internal/entitlement::pxcloud_next_internal_entitlement_Guard
               (undefined8 param_1,undefined8 param_2,char *param_3,int param_4,char *param_5,
               int param_6,char *param_7,int param_8)

{
  struct___F_uintptr__X0_string__X1_string__X2_string__ *psVar1;
  undefined1 uStack0000000000000000;
  undefined8 uStack0000000000000008;
  undefined8 uStack0000000000000010;
  char *pcStack0000000000000018;
  int iStack0000000000000020;
  char *pcStack0000000000000028;
  int iStack0000000000000030;
  char *pcStack0000000000000038;
  int iStack0000000000000040;
  
  uStack0000000000000008 = param_1;
  pcStack0000000000000018 = param_3;
  uStack0000000000000010 = param_2;
  pcStack0000000000000028 = param_5;
  iStack0000000000000020 = param_4;
  iStack0000000000000030 = param_6;
  pcStack0000000000000038 = param_7;
  iStack0000000000000040 = param_8;
  while (&uStack0000000000000000 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  psVar1 = runtime::runtime_newobject
                     (&struct___F_uintptr__X0_string__X1_string__X2_string_____Struct_type.Type);
  psVar1->F = (uintptr)pxcloud_next_internal_entitlement_Guard_func1;
  (psVar1->X0).len = iStack0000000000000020;
  (psVar1->X0).str = pcStack0000000000000018;
  (psVar1->X1).len = iStack0000000000000030;
  (psVar1->X1).str = pcStack0000000000000028;
  (psVar1->X2).len = iStack0000000000000040;
  (psVar1->X2).str = pcStack0000000000000038;
  pxcloud_next_internal_entitlement_guard
            (uStack0000000000000008,uStack0000000000000010,psVar1,1000000000);
  return;
}

