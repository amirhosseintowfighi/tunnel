// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.Run.func5
// address: 0x71eac0
// body: available
// range: 0x71eac0-0x71eca0 inclusive
// range: 0x71ecaf-0x71ecb8 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a64ca0 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/session.go:631
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.Run.func5() ???
   Golang signature [params_missing, return_info_missing, closure]: func(.context, ???) ??? */

void pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_Run_func5
               (struct___F_uintptr__X0_chan_struct_____X1_context_Context__X2__tunnel_Stats__X3__tunnel_Config__
                *_context)

{
  int iVar1;
  char *pcVar2;
  undefined8 *puVar3;
  pxcloud_next_internal_tunnel_Config *ppVar4;
  undefined8 *puVar5;
  pxcloud_next_internal_tunnel_Config *ppVar6;
  sdword sVar7;
  unsafe_Pointer pvVar8;
  multireturn_int_bool_ mVar9;
  undefined8 local_180 [16];
  undefined1 local_100 [119];
  undefined1 local_89;
  uint16 local_88 [4];
  context_Context_itab *local_80;
  time_Ticker *local_78;
  pxcloud_next_internal_tunnel_Stats *local_70;
  unsafe_Pointer local_68;
  runtime_scase local_60;
  <_chan_struct___ local_50;
  unsafe_Pointer pvStack_48;
  code *local_40;
  time_Ticker *local_38;
  code *local_30;
  chan_struct___ local_28;
  pxcloud_next_internal_tunnel_Config *local_20;
  code **local_18;
  code **ppcStack_10;
  
  pvVar8 = (unsafe_Pointer)0x0;
  while (local_100 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack();
  }
  local_28 = _context->X0;
  local_80 = (_context->X1).tab;
  local_68 = (_context->X1).data;
  local_70 = _context->X2;
  local_20 = _context->X3;
  local_30 = pxcloud_next_internal_tunnel_Run_func5_deferwrap1;
  local_18 = &local_30;
  local_89 = 1;
  ppcStack_10 = pvVar8;
  local_78 = time::time_NewTicker(1000000000);
  local_40 = pxcloud_next_internal_tunnel_Run_func5_deferwrap2;
  ppcStack_10 = &local_40;
  local_89 = 3;
  local_38 = local_78;
  while( true ) {
    local_50 = (*local_80->Done)(local_68);
    local_60.c = local_78->C;
    local_60.elem = pvVar8;
    pvStack_48 = pvVar8;
    mVar9 = runtime::runtime_selectgo(&local_60,local_88,(uintptr *)0x0,0,2,true);
    if (mVar9.~r0 != 0) break;
    sVar7 = 3;
    puVar3 = local_180;
    ppVar4 = local_20;
    do {
      ppVar6 = ppVar4;
      puVar5 = puVar3;
      iVar1 = (ppVar6->Role).len;
      *puVar5 = (ppVar6->Role).str;
      puVar5[1] = iVar1;
      iVar1 = (ppVar6->Listen).len;
      puVar5[2] = (ppVar6->Listen).str;
      puVar5[3] = iVar1;
      iVar1 = (ppVar6->Peer).len;
      puVar5[4] = (ppVar6->Peer).str;
      puVar5[5] = iVar1;
      iVar1 = (ppVar6->Carrier).len;
      puVar5[6] = (ppVar6->Carrier).str;
      puVar5[7] = iVar1;
      sVar7 = sVar7 + -1;
      puVar3 = puVar5 + 8;
      ppVar4 = (pxcloud_next_internal_tunnel_Config *)&ppVar6->Profile;
    } while (sVar7 != 0);
    iVar1 = (ppVar6->Profile).len;
    puVar5[8] = (ppVar6->Profile).str;
    puVar5[9] = iVar1;
    iVar1 = (ppVar6->Tun).len;
    puVar5[10] = (ppVar6->Tun).str;
    puVar5[0xb] = iVar1;
    pcVar2 = (ppVar6->Address).str;
    puVar5[0xb] = (ppVar6->Tun).len;
    puVar5[0xc] = pcVar2;
    pxcloud_next_internal_tunnel___Stats__WriteStatus(local_70);
  }
  local_89 = 1;
  (**ppcStack_10)(*ppcStack_10,mVar9.~r1);
  local_89 = 0;
  (**local_18)();
  return;
}

