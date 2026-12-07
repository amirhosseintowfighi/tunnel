// rea decompile_all
// name: pxcloud-next/internal/carrier::pxcloud-next/internal/carrier.BatchUDP
// address: 0x70df00
// body: available
// range: 0x70df00-0x70e06e inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x0070df4e) */
/* WARNING: Removing unreachable block (ram,0x0070e009) */
/* Golang function info: {@address 00a624f0 "Flags: []"}
   Golang source: pxcloud-next/internal/carrier/udp_batch_linux.go:21
   Golang stacktrace signature: func pxcloud-next/internal/carrier.BatchUDP(8) ??? */

undefined1  [16]
pxcloud-next/internal/carrier::pxcloud_next_internal_carrier_BatchUDP(net_UDPConn *param_1)

{
  golang_org_x_net_ipv4_PacketConn *pgVar1;
  pxcloud_next_internal_carrier_batchUDPConn *ppVar2;
  __uint8 *p_Var3;
  int iVar4;
  undefined1 auVar5 [16];
  __uint8 _Var6;
  interface___ iVar7;
  undefined1 uStack0000000000000000;
  net_UDPConn *pnStack0000000000000008;
  
  pnStack0000000000000008 = param_1;
  while (&uStack0000000000000000 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  pgVar1 = (golang_org_x_net_ipv4_PacketConn *)
           golang.org/x/net/ipv4::golang_org_x_net_ipv4_NewPacketConn
                     (&net::_net_UDPConn__implements__net_PacketConn__itab,pnStack0000000000000008);
  ppVar2 = runtime::runtime_newobject
                     (&pxcloud_next_internal_carrier_batchUDPConn___Struct_type.Type);
  ppVar2->UDPConn = pnStack0000000000000008;
  ppVar2->batch = pgVar1;
  _Var6 = runtime::runtime_makeslice(&uint8___Uint8_type,0x3fffc0,0x3fffc0);
  for (iVar4 = 0; iVar4 < 0x40; iVar4 = iVar4 + 1) {
    p_Var3 = *runtime::runtime_newobject(&_1___uint8___Array_type.Type);
    p_Var3->len = 0xffff;
    p_Var3->cap = -(iVar4 * 0xffff + -0x3fffc0);
    p_Var3->array = _Var6.array + iVar4 * 0xffff;
    ppVar2->messages[iVar4].Buffers.len = 1;
    ppVar2->messages[iVar4].Buffers.cap = 1;
    ppVar2->messages[iVar4].Buffers.array = p_Var3;
  }
  iVar7.data = &DAT_00b58740;
  iVar7.tab = (interface____itab *)&time::time_Time___Struct_type;
  sync/atomic::sync_atomic___Value__Store(&ppVar2->readDeadline,iVar7);
  auVar5._8_8_ = ppVar2;
  auVar5._0_8_ = &_pxcloud_next_internal_carrier_batchUDPConn__implements__net_PacketConn__itab;
  return auVar5;
}

