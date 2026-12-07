// rea decompile_all
// name: pxcloud-next/internal/carrier::pxcloud-next/internal/carrier.dtlsOrderKey
// address: 0x70ef20
// body: available
// range: 0x70ef20-0x70efe1 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a627c0 "Flags: []"}
   Golang source: pxcloud-next/internal/carrier/udp_batch_linux.go:147
   Golang stacktrace signature: func pxcloud-next/internal/carrier.dtlsOrderKey(8) ??? */

undefined1  [24]
pxcloud-next/internal/carrier::pxcloud_next_internal_carrier_dtlsOrderKey(undefined8 *param_1)

{
  char *pcVar1;
  int iVar2;
  uint uVar4;
  undefined1 auVar3 [24];
  
  if ((((((internal_abi_ITab *)param_1[6] != &net::_net_UDPAddr__implements__net_Addr__itab) ||
        (param_1[7] == 0)) || (((dword)param_1[10] >> 5 & 1) != 0)) ||
      ((param_1[1] != 1 || (iVar2 = param_1[8], iVar2 < 0xd)))) ||
     ((int)((undefined8 *)*param_1)[1] < iVar2)) {
    return ZEXT824(0);
  }
  pcVar1 = *(char **)*param_1;
  if (((*pcVar1 != '\x17') || (pcVar1[1] != -2)) ||
     ((pcVar1[2] != -3 || ((pcVar1[3] != '\0' || (pcVar1[4] != '\x01')))))) {
    return ZEXT824(0);
  }
  if (iVar2 != (ushort)(*(ushort *)(pcVar1 + 0xb) << 8 | *(ushort *)(pcVar1 + 0xb) >> 8) + 0xd) {
    return ZEXT824(0);
  }
  uVar4 = 0;
  for (iVar2 = 0; iVar2 < 6; iVar2 = iVar2 + 1) {
    uVar4 = uVar4 << 8 | (uint)(byte)pcVar1[iVar2 + 5];
  }
  auVar3._8_8_ = param_1[7];
  auVar3._0_8_ = uVar4;
  auVar3._16_8_ = 1;
  return auVar3;
}

