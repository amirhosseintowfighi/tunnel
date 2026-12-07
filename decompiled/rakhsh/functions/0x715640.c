// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.Config.DTLSConfig.func1
// address: 0x715640
// body: available
// range: 0x715640-0x715796 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a63b38 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/config.go:202
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.Config.DTLSConfig.func1(struct?
   {8, 8, 8}, struct? {8, 8, 8}) ???
   Golang signature [params_missing, return_info_missing, closure]: func(.context, ???) ??? */

undefined1  [16]
pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_Config_DTLSConfig_func1
          (struct___F_uintptr__X0___uint8__ *_context)

{
  __byte *in_RAX;
  errors_errorString *peVar1;
  int iVar2;
  byte bVar3;
  int in_RBX;
  bool bVar4;
  undefined1 auVar5 [16];
  undefined1 auVar6 [16];
  undefined1 uStack0000000000000000;
  __byte *p_Stack0000000000000008;
  undefined1 local_70 [16];
  undefined8 local_60;
  undefined8 uStack_58;
  undefined8 local_38;
  undefined8 uStack_30;
  undefined8 local_28;
  undefined8 uStack_20;
  int local_18;
  uint8 *local_10;
  
  p_Stack0000000000000008 = in_RAX;
  while (&uStack0000000000000000 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack();
  }
  local_10 = (_context->X0).array;
  if (in_RBX == 0) {
    peVar1 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (peVar1->s).len = 0x15;
    (peVar1->s).str =
         "peer identity missingKCP frame exceeds MTUobserved_peak_packetsconfigure TUN: %s: %wblock device requiredread-only file systempackage not installedlink has been severedstate not recoverabletrace/breakpoint trapuser defined signal 1user defined signal 2virtual timer expired/proc/self/setgroups"
    ;
    auVar5._8_8_ = peVar1;
    auVar5._0_8_ = &errors::_errors_errorString__implements__error__itab;
    return auVar5;
  }
  local_18 = (_context->X0).len;
  _local_70 = crypto/sha256::crypto_sha256_Sum256(*p_Stack0000000000000008);
  local_38 = local_70._0_8_;
  uStack_30 = local_70._8_8_;
  local_28 = local_60;
  uStack_20 = uStack_58;
  if (local_18 == 0x20) {
    bVar3 = 0;
    for (iVar2 = 0; iVar2 < 0x20; iVar2 = iVar2 + 1) {
      bVar3 = bVar3 | local_10[iVar2] ^ *(byte *)((int)&local_38 + iVar2);
    }
    bVar4 = bVar3 == 0;
  }
  else {
    bVar4 = false;
  }
  if (bVar4) {
    return ZEXT816(0);
  }
  peVar1 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
  (peVar1->s).len = 0x19;
  (peVar1->s).str = &DAT_00826f9e;
  auVar6._8_8_ = peVar1;
  auVar6._0_8_ = &errors::_errors_errorString__implements__error__itab;
  return auVar6;
}

