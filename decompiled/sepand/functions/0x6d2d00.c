// rea decompile_all
// name: main.(*Policy).Permits
// address: 0x6d2d00
// body: available
// range: 0x6d2d00-0x6d2f28 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___Policy__Permits(main_Policy *p,__uint8 packet,bool ~r0)

{
  uint uVar1;
  dword dVar2;
  uint64 uVar3;
  char extraout_AL;
  char extraout_AL_00;
  main_Policy *extraout_RAX;
  uint in_RCX;
  uint extraout_RCX;
  uint uVar4;
  net_netip_Prefix *pnVar5;
  undefined7 in_register_00000019;
  byte *pbVar6;
  byte *extraout_RBX;
  undefined1 *puVar7;
  undefined1 *unaff_RBP;
  undefined1 *puVar8;
  uint in_RDI;
  uint extraout_RDI;
  uint uVar9;
  int iVar10;
  dword dVar11;
  int unaff_R14;
  uint64 ~r0addrlo_1;
  uint64 ~r0addrlo;
  
  pbVar6 = (byte *)CONCAT71(in_register_00000019,~r0);
  do {
                    /* Unresolved local var: int ihl@[???]
                       Unresolved local var: uint32 sum@[???] */
    puVar7 = (undefined1 *)register0x00000020;
    puVar8 = unaff_RBP;
    if (*(undefined1 **)(unaff_R14 + 0x10) < register0x00000020) {
      puVar8 = (undefined1 *)((int)register0x00000020 + -8);
      *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
      *(byte **)((int)register0x00000020 + 0x10) = pbVar6;
      if ((((p == (main_Policy *)0x0) || ((int)in_RCX < 0x14)) || (p->mtu < (int)in_RCX)) ||
         (*pbVar6 >> 4 != 4)) {
        return;
      }
      uVar9 = (uint)(*pbVar6 & 0xf) * 4;
      if (((uVar9 < 0x14) || ((int)in_RCX < (int)uVar9)) ||
         ((in_RCX != (ushort)(*(ushort *)(pbVar6 + 2) << 8 | *(ushort *)(pbVar6 + 2) >> 8) ||
          (pbVar6[8] == 0)))) {
        return;
      }
      dVar11 = 0;
      uVar4 = 0;
      while( true ) {
        if ((int)uVar9 <= (int)uVar4) goto LAB_006d2db9;
        uVar1 = uVar4 + 2;
        if (in_RDI < uVar1) goto LAB_006d2ef1;
        if (uVar1 < uVar4) break;
                    /* Unresolved local var: int offset@[???] */
        dVar11 = dVar11 + (ushort)(*(ushort *)(pbVar6 + uVar4) << 8 |
                                  *(ushort *)(pbVar6 + uVar4) >> 8);
        uVar4 = uVar1;
      }
      *(undefined8 *)((int)register0x00000020 + -0x70) = 0x6d2ef1;
      runtime_panicBounds();
LAB_006d2ef1:
      puVar7 = (undefined1 *)((int)register0x00000020 + -0x68);
      *(undefined8 *)((int)register0x00000020 + -0x70) = 0x6d2ef6;
      runtime_panicBounds();
      p = extraout_RAX;
      in_RCX = extraout_RCX;
      pbVar6 = extraout_RBX;
      in_RDI = extraout_RDI;
    }
    *(main_Policy **)(puVar7 + 8) = p;
    *(byte **)(puVar7 + 0x10) = pbVar6;
    *(uint *)(puVar7 + 0x18) = in_RCX;
    *(uint *)(puVar7 + 0x20) = in_RDI;
    *(undefined8 *)(puVar7 + -8) = 0x6d2f10;
    runtime_morestack_noctxt();
    p = *(main_Policy **)(puVar7 + 8);
    pbVar6 = *(byte **)(puVar7 + 0x10);
    in_RCX = *(uint *)(puVar7 + 0x18);
    in_RDI = *(uint *)(puVar7 + 0x20);
    register0x00000020 = (BADSPACEBASE *)puVar7;
    unaff_RBP = puVar8;
  } while( true );
LAB_006d2db9:
  for (; dVar11 >> 0x10 != 0; dVar11 = (dVar11 >> 0x10) + (dVar11 & 0xffff)) {
  }
  if (dVar11 != 0xffff) {
    return;
  }
  *(main_Policy **)((int)register0x00000020 + 8) = p;
  pnVar5 = (p->sources).array;
  dVar11 = *(dword *)(pbVar6 + 0xc);
  dVar2 = *(dword *)(pbVar6 + 0x10);
  iVar10 = (p->sources).len;
  *(uint *)((int)register0x00000020 + -0x28) =
       (dword)(dVar11 >> 0x18 | (dVar11 & 0xff0000) >> 8 | (dVar11 & 0xff00) << 8 | dVar11 << 0x18)
       | 0xffff00000000;
  *(uint *)((int)register0x00000020 + -0x30) =
       (dword)(dVar2 >> 0x18 | (dVar2 & 0xff0000) >> 8 | (dVar2 & 0xff00) << 8 | dVar2 << 0x18) |
       0xffff00000000;
  *(net_netip_addrDetail **)((int)register0x00000020 + -0x10) = net_netip_z4.value;
  do {
    if (iVar10 < 1) {
LAB_006d2e84:
      if (0 < iVar10) {
        pnVar5 = (p->destinations).array;
        iVar10 = (p->destinations).len;
        while (0 < iVar10) {
          *(int *)((int)register0x00000020 + -0x20) = iVar10;
          *(net_netip_Prefix **)((int)register0x00000020 + -0x18) = pnVar5;
          uVar3 = (pnVar5->ip).addr.hi;
          *(undefined8 *)((int)register0x00000020 + -0x70) = 0x6d2edb;
          net_netip_Prefix_Contains
                    (*(net_netip_Prefix *)((int)register0x00000020 + -0x68),
                     *(net_netip_Addr *)((int)register0x00000020 + -0x48),SUB81(uVar3,0));
          if (extraout_AL_00 != '\0') {
            return;
          }
          pnVar5 = (net_netip_Prefix *)(*(int *)((int)register0x00000020 + -0x18) + 0x20);
          iVar10 = *(int *)((int)register0x00000020 + -0x20) + -1;
        }
      }
      return;
    }
    *(int *)((int)register0x00000020 + -0x20) = iVar10;
    *(net_netip_Prefix **)((int)register0x00000020 + -0x18) = pnVar5;
    uVar3 = (pnVar5->ip).addr.hi;
    *(undefined8 *)((int)register0x00000020 + -0x70) = 0x6d2e69;
    net_netip_Prefix_Contains
              (*(net_netip_Prefix *)((int)register0x00000020 + -0x68),
               *(net_netip_Addr *)((int)register0x00000020 + -0x48),SUB81(uVar3,0));
    if (extraout_AL != '\0') {
      iVar10 = *(int *)((int)register0x00000020 + -0x20);
      p = *(main_Policy **)((int)register0x00000020 + 8);
      goto LAB_006d2e84;
    }
    pnVar5 = (net_netip_Prefix *)(*(int *)((int)register0x00000020 + -0x18) + 0x20);
    iVar10 = *(int *)((int)register0x00000020 + -0x20) + -1;
    p = *(main_Policy **)((int)register0x00000020 + 8);
  } while( true );
}

