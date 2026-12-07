// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.Endpoint
// address: 0x714520
// body: available
// range: 0x714520-0x7145fa inclusive
// range: 0x714600-0x714789 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x00714600) */
/* Golang function info: {@address 00a63a38 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/config.go:108
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.Endpoint(struct? {8, 8}) ??? */

undefined1  [24]
pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_Endpoint(char *param_1,int param_2)

{
  undefined1 auVar1 [24];
  undefined1 auVar2 [24];
  char extraout_AL;
  bool bVar3;
  char cVar4;
  int iVar5;
  net_UDPAddr *pnVar6;
  errors_errorString *peVar7;
  uint8 *puVar9;
  uint8 *puVar10;
  undefined1 auVar8 [24];
  int iVar11;
  string hostport;
  multireturn_int_error_ mVar12;
  net_IP self;
  multireturn_string_string_error_ mVar13;
  char *pcStack0000000000000008;
  undefined8 local_90;
  undefined8 uStack_88;
  uint8 *local_10;
  
  pcStack0000000000000008 = param_1;
  while (&local_10 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  hostport.len = param_2;
  hostport.str = pcStack0000000000000008;
  mVar13 = net::net_SplitHostPort(hostport);
  if (mVar13.~r2.tab != (error_itab *)0x0) {
    auVar2._16_8_ = 0;
    auVar2._0_8_ = mVar13.~r2.tab;
    auVar2._8_8_ = mVar13.~r2.data;
    return auVar2 << 0x40;
  }
  local_10 = *runtime::runtime_newobject(&_16_uint8___Array_type.Type);
  net::net_parseIP(mVar13.~r0);
  *(undefined8 *)local_10 = local_90;
  *(undefined8 *)(local_10 + 8) = uStack_88;
  if (extraout_AL == '\0') {
    puVar9 = (uint8 *)0x0;
    iVar5 = 0;
  }
  else {
    iVar5 = 0x10;
    puVar9 = local_10;
  }
  mVar12 = strconv::strconv_Atoi(mVar13.~r1);
  if (mVar12.~r1.tab != (error_itab *)0x0) {
    auVar1._16_8_ = 0;
    auVar1._0_8_ = mVar12.~r1.tab;
    auVar1._8_8_ = mVar12.~r1.data;
    return auVar1 << 0x40;
  }
  pnVar6 = runtime::runtime_newobject(&net::net_UDPAddr___Struct_type.Type);
  (pnVar6->IP).len = iVar5;
  (pnVar6->IP).cap = iVar5;
  (pnVar6->IP).array = puVar9;
  pnVar6->Port = mVar12.~r0;
  if (iVar5 == 4) {
    puVar10 = puVar9;
  }
  else {
    if (iVar5 == 0x10) {
      for (iVar11 = 0; iVar11 < 10; iVar11 = iVar11 + 1) {
        if (puVar9[iVar11] != 0) goto LAB_0071472e;
      }
      if ((puVar9[10] == 0xff) && (puVar9[0xb] == 0xff)) {
        puVar10 = puVar9 + 0xc;
        goto LAB_00714652;
      }
    }
LAB_0071472e:
    puVar10 = (uint8 *)0x0;
  }
LAB_00714652:
  if (puVar10 == (uint8 *)0x0) {
    bVar3 = true;
  }
  else {
    self.len = iVar5;
    self.array = puVar9;
    self.cap = iVar5;
    bVar3 = net::net_IP_IsUnspecified(self);
  }
  if (bVar3 == false) {
    bVar3 = net::net_IP_IsMulticast(pnVar6->IP);
    if (bVar3) {
      cVar4 = '\x01';
    }
    else {
      cVar4 = net::net_IP_Equal(pnVar6->IP);
    }
  }
  else {
    cVar4 = '\x01';
  }
  if ((cVar4 == '\0') && (pnVar6->Port - 0x400U < 0xfc00)) {
    return ZEXT824(pnVar6);
  }
  peVar7 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
  (peVar7->s).len = 0x46;
  (peVar7->s).str = &DAT_00835784;
  auVar8._0_16_ = ZEXT816(0x83d800) << 0x40;
  auVar8._16_8_ = peVar7;
  return auVar8;
}

